//go:build darwin && cgo && docktest && !ci

package ui

import (
	"os"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"github.com/go-gl/glfw/v3.4/glfw"
)

// AppKit needs the OS main thread while Go runs tests on worker goroutines.
// This native test does not create an OpenGL context, so it also runs on Mac VMs.
func TestMain(m *testing.M) {
	PrepareApplication()
	if err := glfw.Init(); err != nil {
		panic(err)
	}
	done := make(chan int, 1)
	go func() { done <- m.Run() }()
	for {
		select {
		case code := <-done:
			closeDock()
			glfw.Terminate()
			os.Exit(code)
		default:
			pumpDockTestEvents()
		}
	}
}

func TestDockNativeActivationPolicy(t *testing.T) {
	if policy := dockTestPolicy(); policy != 1 {
		t.Fatalf("GLFW overwrote accessory startup policy: %d", policy)
	}
	setDockVisible(true)
	if policy := dockTestPolicy(); policy != 0 {
		t.Fatalf("visible policy = %d, want Regular", policy)
	}
	for i := 0; i < 20; i++ {
		setDockVisible(true)
		setDockVisible(false)
	}
	if policy := dockTestPolicy(); policy != 1 {
		t.Fatalf("hidden policy = %d, want Accessory", policy)
	}
}

func TestDockNativeReopenAndQuitCallbacks(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	shown, quit := make(chan struct{}, 1), make(chan struct{}, 1)
	installDock(func() { shown <- struct{}{} }, func() { quit <- struct{}{} })
	defer closeDock()
	dockTestAction(0)
	select {
	case <-shown:
	case <-time.After(3 * time.Second):
		t.Fatal("native reopen did not reach the shared activation callback")
	}
	dockTestAction(1)
	select {
	case <-quit:
	case <-time.After(3 * time.Second):
		t.Fatal("native quit did not reach the process shutdown callback")
	}
}

func TestDockNativeMinimizeTrayAndFocus(t *testing.T) {
	dockNativeTestWindows(0)
	defer dockNativeTestWindows(3)
	setDockVisible(true)
	focusMainWindow()
	deadline := time.Now().Add(3 * time.Second)
	for dockNativeTestWindowState()&6 != 6 {
		if time.Now().After(deadline) {
			t.Fatalf("main Cocoa window was not shown and focused: state=%d policy=%d", dockNativeTestWindowState(), dockTestPolicy())
		}
		time.Sleep(10 * time.Millisecond)
	}
	dockNativeTestWindows(1)
	if dockTestPolicy() != 0 {
		t.Fatal("minimizing changed Regular policy")
	}
	deadline = time.Now().Add(3 * time.Second)
	for dockNativeTestWindowState()&1 == 0 {
		if time.Now().After(deadline) {
			t.Fatal("test window was not minimized")
		}
		time.Sleep(10 * time.Millisecond)
	}
	focusMainWindow()
	deadline = time.Now().Add(3 * time.Second)
	for dockNativeTestWindowState()&1 != 0 {
		if time.Now().After(deadline) {
			t.Fatal("reopening failed to restore a minimized Cocoa window")
		}
		time.Sleep(10 * time.Millisecond)
	}
	setDockVisible(false)
	dockNativeTestWindows(2)
	if dockTestPolicy() != 1 {
		t.Fatal("the secondary tray window restored the Dock icon")
	}
	setDockVisible(true)
	focusMainWindow()
	if dockTestPolicy() != 0 {
		t.Fatal("reopening failed to restore Regular policy")
	}
}
