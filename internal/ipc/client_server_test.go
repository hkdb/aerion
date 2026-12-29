//go:build !windows

package ipc

import (
	"context"
	"testing"
	"time"
)

// TestBroadcastReachesConnectedClient covers the main → composer direction:
// a client that connected with a long-lived context keeps receiving server
// broadcasts for as long as that context lives. (A composer once passed a
// connect-timeout context here and silently stopped listening after it.)
func TestBroadcastReachesConnectedClient(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir()) // keep the socket out of the real runtime dir

	tokenMgr, err := NewTokenManager()
	if err != nil {
		t.Fatalf("NewTokenManager: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start runs the accept loop until ctx is cancelled, so it goes in a
	// goroutine exactly as app/ipc.go does.
	server := NewServer(tokenMgr)
	startErr := make(chan error, 1)
	go func() { startErr <- server.Start(ctx) }()
	defer func() { _ = server.Stop() }()

	// Wait for the socket to be listening.
	var client Client
	connectDeadline := time.Now().Add(2 * time.Second)
	for {
		select {
		case err := <-startErr:
			t.Fatalf("server.Start returned early: %v", err)
		default:
		}
		client = NewClient(server.Address())
		received := make(chan Message, 4)
		client.OnMessage(func(msg Message) { received <- msg })
		err := client.Connect(ctx, tokenMgr.GetToken())
		if err == nil {
			defer func() { _ = client.Close() }()
			runBroadcastChecks(t, server, received)
			return
		}
		if time.Now().After(connectDeadline) {
			t.Fatalf("client.Connect: %v", err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func runBroadcastChecks(t *testing.T, server Server, received <-chan Message) {
	t.Helper()

	// The server registers the client synchronously during the handshake, but
	// give Broadcast a moment in case the accept goroutine is still finishing.
	deadline := time.Now().Add(2 * time.Second)
	for len(server.Clients()) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("client never became visible to the server")
		}
		time.Sleep(10 * time.Millisecond)
	}

	for i, theme := range []string{"dark", "system:github-light:dracula"} {
		msg, err := NewMessage(TypeThemeChanged, ThemeChangedPayload{Theme: theme})
		if err != nil {
			t.Fatalf("NewMessage: %v", err)
		}
		if err := server.Broadcast(msg); err != nil {
			t.Fatalf("Broadcast %d: %v", i, err)
		}

		select {
		case got := <-received:
			if got.Type != TypeThemeChanged {
				t.Fatalf("broadcast %d: type = %q, want %q", i, got.Type, TypeThemeChanged)
			}
			var payload ThemeChangedPayload
			if err := got.ParsePayload(&payload); err != nil {
				t.Fatalf("broadcast %d: ParsePayload: %v", i, err)
			}
			if payload.Theme != theme {
				t.Fatalf("broadcast %d: theme = %q, want %q", i, payload.Theme, theme)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("broadcast %d never reached the client", i)
		}
		time.Sleep(50 * time.Millisecond)
	}
}
