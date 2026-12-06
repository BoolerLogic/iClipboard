//go:build darwin && cgo && !ci

package ui

/*
#cgo CFLAGS: -x objective-c -fblocks
#cgo docktest CFLAGS: -DICLIPBOARD_DOCK_TEST
#cgo LDFLAGS: -framework AppKit
void iclipboardDockPrepare(void);
void iclipboardDockInstall(void);
void iclipboardDockClose(void);
void iclipboardDockSetVisible(int visible);
void iclipboardDockFocus(void);
int iclipboardDockPolicy(void);
*/
import "C"

import (
	"sync/atomic"

	"fyne.io/fyne/v2"
	"github.com/go-gl/glfw/v3.4/glfw"
)

type dockActions struct{ show, quit func() }

var macDockActions atomic.Pointer[dockActions]

// PrepareApplication must run on the main goroutine before Fyne/GLFW creates
// any windows. GLFW otherwise forces Regular at init, even with LSUIElement.
func PrepareApplication() {
	glfw.InitHint(glfw.CocoaMenubar, glfw.False)
	C.iclipboardDockPrepare()
}

func installDock(show, quit func()) {
	macDockActions.Store(&dockActions{show, quit})
	C.iclipboardDockInstall()
}

func closeDock() {
	macDockActions.Store(nil)
	C.iclipboardDockClose()
}

func setDockVisible(visible bool) {
	if visible {
		C.iclipboardDockSetVisible(1)
	} else {
		C.iclipboardDockSetVisible(0)
	}
}
func focusMainWindow() { C.iclipboardDockFocus() }

//export iclipboardDockAction
func iclipboardDockAction(action C.int) {
	actions := macDockActions.Load()
	if actions == nil {
		return
	}
	callback := actions.show
	if action == 1 {
		callback = actions.quit
	}
	// Leave the native event handler before queueing work in Fyne's runtime.
	go func() {
		if macDockActions.Load() != actions {
			return
		}
		fyne.Do(func() {
			if macDockActions.Load() == actions {
				callback()
			}
		})
	}()
}
