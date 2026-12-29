//go:build windows

package platform

import (
	"sync"
	"time"

	"github.com/hkdb/aerion/internal/logging"
	"golang.org/x/sys/windows"
)

// Focus guard for the Wails main window (#554).
//
// A native dialog (file picker, save, directory) disables its owner window.
// Windows can still deliver WM_SETFOCUS to that disabled owner; Wails v2
// answers every WM_SETFOCUS by asking WebView2 to MoveFocus, and WebView2
// Runtime 159+ refuses that on a disabled window with E_INVALIDARG. go-webview2
// treats the refusal as fatal and calls os.Exit(1), so the app vanishes the
// moment a dialog opens. Upstream fixes are unmerged (wailsapp/wails#6748,
// wailsapp/go-webview2#41).
//
// The guard subclasses the main window's procedure. WM_SETFOCUS that arrives
// while the window is disabled is swallowed and remembered; once WM_ENABLE
// re-enables the window the focus is replayed with SetFocus, so Wails moves
// focus into the WebView on an enabled window and typing works right after
// the dialog closes. Every other message goes to Wails untouched. Only Win32
// semantics are relied on, not Wails internals.

const (
	wmSetFocus  = 0x0007
	wmEnable    = 0x000A
	gwOwner     = 4
	gwlpWndProc = ^uintptr(3) // GWLP_WNDPROC = -4
)

var (
	procGetWindow         = user32.NewProc("GetWindow")
	procIsWindowEnabled   = user32.NewProc("IsWindowEnabled")
	procSetFocus          = user32.NewProc("SetFocus")
	procSetWindowLongPtrW = user32.NewProc("SetWindowLongPtrW")
	procCallWindowProcW   = user32.NewProc("CallWindowProcW")
)

var (
	focusGuardMu       sync.Mutex
	focusGuardHwnd     uintptr
	focusGuardOrigProc uintptr
	focusGuardCallback uintptr // NewCallback result, created once
	focusDeferred      bool
)

// InstallFocusGuard subclasses this process's top-level window so a focus
// request during a native dialog cannot take the process down. Idempotent.
// Wails creates the window before OnStartup, so the lookup normally succeeds
// on the first try; a short retry covers the odd ordering.
func InstallFocusGuard() {
	focusGuardMu.Lock()
	installed := focusGuardHwnd != 0
	focusGuardMu.Unlock()
	if installed {
		return
	}
	if installFocusGuardOnce() {
		return
	}
	go func() {
		for i := 0; i < 20; i++ {
			time.Sleep(100 * time.Millisecond)
			if installFocusGuardOnce() {
				return
			}
		}
		log := logging.WithComponent("platform.focusguard")
		log.Warn().Msg("Main window not found; focus guard not installed")
	}()
}

func installFocusGuardOnce() bool {
	hwnd := findOwnTopLevelWindow()
	if hwnd == 0 {
		return false
	}
	log := logging.WithComponent("platform.focusguard")
	focusGuardMu.Lock()
	defer focusGuardMu.Unlock()
	if focusGuardHwnd != 0 {
		return true
	}
	if focusGuardCallback == 0 {
		focusGuardCallback = windows.NewCallback(focusGuardWndProc)
	}
	orig, _, err := procSetWindowLongPtrW.Call(hwnd, gwlpWndProc, focusGuardCallback)
	if orig == 0 {
		log.Warn().Err(err).Msg("Failed to subclass main window")
		return false
	}
	focusGuardHwnd = hwnd
	focusGuardOrigProc = orig
	log.Debug().Uint64("hwnd", uint64(hwnd)).Msg("Focus guard installed")
	return true
}

// findOwnTopLevelWindow returns the visible, unowned top-level window that
// belongs to this process, or 0. Both the main window and a detached
// composer process have exactly one.
func findOwnTopLevelWindow() uintptr {
	pid := windows.GetCurrentProcessId()
	var found uintptr
	cb := windows.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		var wpid uint32
		windows.GetWindowThreadProcessId(windows.HWND(hwnd), &wpid)
		if wpid != pid || !windows.IsWindowVisible(windows.HWND(hwnd)) {
			return 1 // continue
		}
		owner, _, _ := procGetWindow.Call(hwnd, gwOwner)
		if owner != 0 {
			return 1
		}
		found = hwnd
		return 0 // stop
	})
	_ = windows.EnumWindows(cb, nil)
	return found
}

// focusGuardWndProc runs on the window's thread for every message.
func focusGuardWndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmSetFocus:
		enabled, _, _ := procIsWindowEnabled.Call(hwnd)
		if enabled == 0 {
			// A dialog owns the input right now; Wails would ask WebView2 to
			// MoveFocus and get E_INVALIDARG, which go-webview2 turns into
			// os.Exit(1). Hold the request until the window is enabled again.
			focusDeferred = true
			log := logging.WithComponent("platform.focusguard")
			log.Debug().Msg("Focus deferred while window disabled")
			return 0
		}
	case wmEnable:
		ret, _, _ := procCallWindowProcW.Call(focusGuardOrigProc, hwnd, msg, wparam, lparam)
		if wparam != 0 && focusDeferred {
			focusDeferred = false
			log := logging.WithComponent("platform.focusguard")
			log.Debug().Msg("Replaying deferred focus")
			procSetFocus.Call(hwnd)
		}
		return ret
	}
	ret, _, _ := procCallWindowProcW.Call(focusGuardOrigProc, hwnd, msg, wparam, lparam)
	return ret
}
