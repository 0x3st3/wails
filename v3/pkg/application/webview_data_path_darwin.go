//go:build darwin && !ios && !server

package application

/*
#cgo CFLAGS: -mmacosx-version-min=10.13 -x objective-c
#cgo LDFLAGS: -framework Foundation -framework WebKit

#import <Foundation/Foundation.h>
#import <WebKit/WebKit.h>
#include <stdlib.h>

#if defined(MAC_OS_X_VERSION_MAX_ALLOWED) && MAC_OS_X_VERSION_MAX_ALLOWED >= 140000
// WebKit refuses to delete a store a web view still holds, which a just-closed
// window can keep doing for a while; the emptied store is harmless if it stays.
API_AVAILABLE(macos(14.0))
static void removeDataStoreAttempt(NSUUID* identifier, int attemptsLeft) {
	[WKWebsiteDataStore removeDataStoreForIdentifier:identifier completionHandler:^(NSError* error) {
		if (error != nil && attemptsLeft > 1) {
			dispatch_after(dispatch_time(DISPATCH_TIME_NOW, 2 * NSEC_PER_SEC), dispatch_get_main_queue(), ^{
				removeDataStoreAttempt(identifier, attemptsLeft - 1);
			});
		}
	}];
}
#endif

static void webviewRemoveDataStore(const char* dataStoreID) {
#if defined(MAC_OS_X_VERSION_MAX_ALLOWED) && MAC_OS_X_VERSION_MAX_ALLOWED >= 140000
	if (@available(macOS 14.0, *)) {
		NSUUID* identifier = [[[NSUUID alloc] initWithUUIDString:[NSString stringWithUTF8String:dataStoreID]] autorelease];
		if (identifier == nil) {
			return;
		}
		// Clearing works while the store is in use, so the data is gone even if deleting the store is refused.
		WKWebsiteDataStore* store = [WKWebsiteDataStore dataStoreForIdentifier:identifier];
		[store removeDataOfTypes:[WKWebsiteDataStore allWebsiteDataTypes]
				   modifiedSince:[NSDate distantPast]
			   completionHandler:^{
			// Let the store fetched above be released before asking to delete it.
			dispatch_async(dispatch_get_main_queue(), ^{
				removeDataStoreAttempt(identifier, 5);
			});
		}];
	}
#endif
}
*/
import "C"

import "unsafe"

func removeWebviewDataStore(path string) {
	id := webviewDataStoreID(path)
	InvokeAsync(func() {
		cID := C.CString(id)
		defer C.free(unsafe.Pointer(cID))
		C.webviewRemoveDataStore(cID)
	})
}
