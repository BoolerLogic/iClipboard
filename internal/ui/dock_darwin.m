//go:build darwin && cgo && !ci

#import <AppKit/AppKit.h>
#import <Carbon/Carbon.h>
#import <dispatch/dispatch.h>

extern void iclipboardDockAction(int action);

// All state below, including observers and Apple-event handlers, is main-thread
// confined. Dispatch also protects callers arriving on a Go worker thread.
static BOOL dockVisible = NO;
static NSUInteger dockRevision = 0;
static id launchObserver = nil;

static void dockOnMain(void (^work)(void)) {
    if ([NSThread isMainThread]) { @autoreleasepool { work(); } }
    else dispatch_async(dispatch_get_main_queue(), ^{ @autoreleasepool { work(); } });
}

static void dockApply(void) {
    NSApplicationActivationPolicy policy = dockVisible ? NSApplicationActivationPolicyRegular : NSApplicationActivationPolicyAccessory;
    if ([NSApp activationPolicy] != policy) [NSApp setActivationPolicy:policy];
}

@interface IClipboardDockController : NSObject
- (void)reopen:(NSAppleEventDescriptor *)event reply:(NSAppleEventDescriptor *)reply;
- (void)quit:(id)sender;
@end
@implementation IClipboardDockController
- (void)reopen:(NSAppleEventDescriptor *)event reply:(NSAppleEventDescriptor *)reply { iclipboardDockAction(0); }
- (void)quit:(id)sender { iclipboardDockAction(1); }
@end
static IClipboardDockController *dockController = nil;

void iclipboardDockPrepare(void) {
    dockOnMain(^{
        [NSApplication sharedApplication];
        if (!dockController) dockController = [[IClipboardDockController alloc] init];
        dockApply();
        // GLFW's CocoaMenubar hint also disables its default menu creation.
        // Supply the standard application menu without changing activation policy.
        if (![NSApp mainMenu]) {
            NSMenu *bar = [[NSMenu alloc] init];
            NSMenuItem *root = [[NSMenuItem alloc] initWithTitle:@"iClipboard" action:nil keyEquivalent:@""];
            NSMenu *menu = [[NSMenu alloc] initWithTitle:@"iClipboard"];
            [menu addItemWithTitle:@"About iClipboard" action:@selector(orderFrontStandardAboutPanel:) keyEquivalent:@""];
            [menu addItem:[NSMenuItem separatorItem]];
            [menu addItemWithTitle:@"Hide iClipboard" action:@selector(hide:) keyEquivalent:@"h"];
            [menu addItemWithTitle:@"Show All" action:@selector(unhideAllApplications:) keyEquivalent:@""];
            [menu addItem:[NSMenuItem separatorItem]];
            NSMenuItem *quit = [menu addItemWithTitle:@"Quit iClipboard" action:@selector(quit:) keyEquivalent:@"q"];
            [quit setTarget:dockController];
            [root setSubmenu:menu];
            [bar addItem:root];
            NSMenu *windows = [[NSMenu alloc] initWithTitle:@"Window"];
            [windows addItemWithTitle:@"Minimize" action:@selector(performMiniaturize:) keyEquivalent:@"m"];
            [windows addItemWithTitle:@"Zoom" action:@selector(performZoom:) keyEquivalent:@""];
            [windows addItem:[NSMenuItem separatorItem]];
            [windows addItemWithTitle:@"Bring All to Front" action:@selector(arrangeInFront:) keyEquivalent:@""];
            NSMenuItem *windowRoot = [[NSMenuItem alloc] initWithTitle:@"Window" action:nil keyEquivalent:@""];
            [windowRoot setSubmenu:windows];
            [bar addItem:windowRoot];
            [NSApp setWindowsMenu:windows];
            [NSApp setMainMenu:bar];
            [windows release]; [windowRoot release];
            [menu release]; [root release]; [bar release];
        }
        if (!launchObserver) {
            launchObserver = [[NSNotificationCenter defaultCenter]
                addObserverForName:NSApplicationDidFinishLaunchingNotification object:nil queue:nil
                usingBlock:^(NSNotification *note) { dockApply(); }];
        }
    });
}

void iclipboardDockInstall(void) {
    dockOnMain(^{
        [[NSAppleEventManager sharedAppleEventManager] setEventHandler:dockController
            andSelector:@selector(reopen:reply:) forEventClass:kCoreEventClass andEventID:kAEReopenApplication];
        dockApply();
    });
}

void iclipboardDockClose(void) {
    dockOnMain(^{
        [[NSAppleEventManager sharedAppleEventManager] removeEventHandlerForEventClass:kCoreEventClass andEventID:kAEReopenApplication];
        if (launchObserver) {
            [[NSNotificationCenter defaultCenter] removeObserver:launchObserver];
            launchObserver = nil;
        }
        ++dockRevision;
    });
}

void iclipboardDockSetVisible(int visible) {
    dockOnMain(^{
        dockVisible = visible != 0;
        NSUInteger revision = ++dockRevision;
        dockApply();
        // AppKit/GLFW may still be completing launch. Reapply on the next native
        // turn, but never let an older queued transition override a newer one.
        dispatch_async(dispatch_get_main_queue(), ^{
            if (dockRevision == revision) dockApply();
        });
    });
}

static void dockFocusWindow(void) {
    if (!dockVisible) return;
    for (NSWindow *window in [NSApp windows]) {
        if ([[window title] isEqualToString:@"iClipboard"]) {
            if ([window isMiniaturized]) [window deminiaturize:nil];
            [window makeKeyAndOrderFront:nil];
            [NSApp activateIgnoringOtherApps:YES];
            break;
        }
    }
}

void iclipboardDockFocus(void) {
    dockOnMain(^{
        dockFocusWindow();
        NSUInteger revision = dockRevision;
        // Accessory -> Regular may need a native event turn before focus sticks.
        dispatch_async(dispatch_get_main_queue(), ^{
            @autoreleasepool {
                if (dockRevision == revision) dockFocusWindow();
            }
        });
    });
}

int iclipboardDockPolicy(void) {
    __block NSInteger policy;
    void (^read)(void) = ^{ policy = [NSApp activationPolicy]; };
    if ([NSThread isMainThread]) read();
    else dispatch_sync(dispatch_get_main_queue(), read);
    return (int)policy;
}

#ifdef ICLIPBOARD_DOCK_TEST
void iclipboardDockTestAction(int action) {
    dockOnMain(^{
        if (action == 1) [dockController quit:nil];
        else [dockController reopen:nil reply:nil];
    });
}
#endif
