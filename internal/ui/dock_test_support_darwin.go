//go:build darwin && cgo && docktest && !ci

package ui

/*
#include <AppKit/AppKit.h>
#include <CoreFoundation/CoreFoundation.h>
int iclipboardDockPolicy(void);
void iclipboardDockTestAction(int action);
static void dockTestPump(void) {
    @autoreleasepool { CFRunLoopRunInMode(kCFRunLoopDefaultMode, 0.01, true); }
}
*/
import "C"

func pumpDockTestEvents()       { C.dockTestPump() }
func dockTestPolicy() int       { return int(C.iclipboardDockPolicy()) }
func dockTestAction(action int) { C.iclipboardDockTestAction(C.int(action)) }
