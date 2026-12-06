//go:build darwin && cgo && docktest && !ci

package ui

/*
#include <AppKit/AppKit.h>
#include <CoreFoundation/CoreFoundation.h>
int iclipboardDockPolicy(void);
void iclipboardDockTestAction(int action);
static NSWindow *testMainWindow = nil;
static NSWindow *testTrayWindow = nil;
static void dockTestSync(void (^work)(void)) {
    if ([NSThread isMainThread]) work();
    else dispatch_sync(dispatch_get_main_queue(), work);
}
static void dockTestWindows(int operation) {
    dockTestSync(^{ @autoreleasepool {
        if (operation == 0) {
            NSRect frame = NSMakeRect(100, 100, 220, 100);
            NSUInteger style = NSWindowStyleMaskTitled | NSWindowStyleMaskMiniaturizable | NSWindowStyleMaskClosable;
            testMainWindow = [[NSWindow alloc] initWithContentRect:frame styleMask:style backing:NSBackingStoreBuffered defer:NO];
            [testMainWindow setReleasedWhenClosed:NO];
            [testMainWindow setTitle:@"iClipboard"];
            [testMainWindow orderFront:nil];
            testTrayWindow = [[NSWindow alloc] initWithContentRect:frame styleMask:style backing:NSBackingStoreBuffered defer:NO];
            [testTrayWindow setReleasedWhenClosed:NO];
            [testTrayWindow setTitle:@"iClipboard-tray-native-test"];
        } else if (operation == 1) {
            [testMainWindow miniaturize:nil];
        } else if (operation == 2) {
            [testMainWindow orderOut:nil];
            [testTrayWindow makeKeyAndOrderFront:nil];
        } else if (operation == 3) {
            [testMainWindow close]; [testMainWindow release]; testMainWindow = nil;
            [testTrayWindow close]; [testTrayWindow release]; testTrayWindow = nil;
        }
    } });
}
static int dockTestWindowState(void) {
    __block int state;
    dockTestSync(^{
        state = ([testMainWindow isMiniaturized] ? 1 : 0)
              | ([testMainWindow isVisible] ? 2 : 0)
              | ([NSApp keyWindow] == testMainWindow ? 4 : 0);
    });
    return state;
}
static void dockTestPump(void) {
    @autoreleasepool {
        CFRunLoopRunInMode(kCFRunLoopDefaultMode, 0.01, true);
        NSEvent *event;
        while ((event = [NSApp nextEventMatchingMask:NSEventMaskAny untilDate:[NSDate distantPast]
                      inMode:NSDefaultRunLoopMode dequeue:YES])) [NSApp sendEvent:event];
        [NSApp updateWindows];
    }
}
*/
import "C"

func pumpDockTestEvents()       { C.dockTestPump() }
func dockTestPolicy() int       { return int(C.iclipboardDockPolicy()) }
func dockTestAction(action int) { C.iclipboardDockTestAction(C.int(action)) }

func dockNativeTestWindows(operation int) { C.dockTestWindows(C.int(operation)) }
func dockNativeTestWindowState() int      { return int(C.dockTestWindowState()) }
