//go:build linux

package platform

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/hkdb/aerion/internal/logging"
)

// PortalSecret returns the per-application master secret from the XDG Secret
// portal (org.freedesktop.portal.Secret). It is only attempted inside a
// Flatpak sandbox: portals are reachable there without any finish-args, and
// the secret lets the credential fallback store derive its key from material
// that never touches disk and that the host keyring keeps per app. Outside
// Flatpak, or when no portal backend is running, ErrPortalUnavailable is
// returned and the caller falls back to a random key file.
//
// The secret is stable for as long as the application stays installed; it
// does not survive a Flatpak uninstall.
func PortalSecret() ([]byte, error) {
	if !IsFlatpak() {
		return nil, ErrPortalUnavailable
	}
	log := logging.WithComponent("secretportal")

	conn, err := dbus.SessionBus()
	if err != nil {
		return nil, fmt.Errorf("%w: session bus: %v", ErrPortalUnavailable, err)
	}
	// Shared session bus — never closed here.

	var hasOwner bool
	if err := conn.BusObject().Call("org.freedesktop.DBus.NameHasOwner", 0, "org.freedesktop.portal.Desktop").Store(&hasOwner); err != nil || !hasOwner {
		return nil, ErrPortalUnavailable
	}
	if !conn.SupportsUnixFDs() {
		return nil, fmt.Errorf("%w: bus does not pass file descriptors", ErrPortalUnavailable)
	}

	// The portal writes the secret into a file descriptor we hand it.
	reader, writer, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("secret portal: pipe: %w", err)
	}
	defer reader.Close()

	handleToken := fmt.Sprintf("aerion_secret_%d", time.Now().UnixNano())
	sender := conn.Names()[0]
	senderPath := strings.ReplaceAll(sender[1:], ".", "_")
	requestPath := dbus.ObjectPath(fmt.Sprintf(
		"/org/freedesktop/portal/desktop/request/%s/%s", senderPath, handleToken,
	))

	matchRule := fmt.Sprintf(
		"type='signal',interface='org.freedesktop.portal.Request',member='Response',path='%s'",
		requestPath,
	)
	if err := conn.BusObject().Call("org.freedesktop.DBus.AddMatch", 0, matchRule).Err; err != nil {
		writer.Close()
		return nil, fmt.Errorf("secret portal: subscribe: %w", err)
	}
	defer conn.BusObject().Call("org.freedesktop.DBus.RemoveMatch", 0, matchRule)

	signals := make(chan *dbus.Signal, 1)
	conn.Signal(signals)
	defer conn.RemoveSignal(signals)

	options := map[string]dbus.Variant{
		"handle_token": dbus.MakeVariant(handleToken),
	}
	obj := conn.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop")
	call := obj.Call("org.freedesktop.portal.Secret.RetrieveSecret", 0, dbus.UnixFD(writer.Fd()), options)
	// Our copy of the write end must be closed so the read below sees EOF once
	// the portal has written and closed its copy.
	writer.Close()
	if call.Err != nil {
		return nil, fmt.Errorf("%w: RetrieveSecret: %v", ErrPortalUnavailable, call.Err)
	}

	// Read the secret while waiting for the response; the portal closes its
	// end when done, so ReadAll returns once the payload is complete.
	type readResult struct {
		data []byte
		err  error
	}
	readCh := make(chan readResult, 1)
	go func() {
		data, rerr := io.ReadAll(reader)
		readCh <- readResult{data, rerr}
	}()

	timeout := time.After(30 * time.Second)
	for {
		select {
		case signal := <-signals:
			if signal == nil || signal.Path != requestPath || signal.Name != "org.freedesktop.portal.Request.Response" {
				continue
			}
			if len(signal.Body) < 1 {
				return nil, fmt.Errorf("%w: empty portal response", ErrPortalUnavailable)
			}
			response, ok := signal.Body[0].(uint32)
			if !ok || response != 0 {
				return nil, fmt.Errorf("%w: portal response %v", ErrPortalUnavailable, signal.Body[0])
			}
			res := <-readCh
			if res.err != nil {
				return nil, fmt.Errorf("secret portal: read: %w", res.err)
			}
			if len(res.data) == 0 {
				return nil, fmt.Errorf("%w: portal returned no secret", ErrPortalUnavailable)
			}
			log.Debug().Int("bytes", len(res.data)).Msg("Retrieved application secret from the Secret portal")
			return res.data, nil
		case <-timeout:
			return nil, fmt.Errorf("%w: timed out waiting for the Secret portal", ErrPortalUnavailable)
		}
	}
}
