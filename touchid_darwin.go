//go:build darwin && cgo

package main

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Foundation -framework LocalAuthentication
#import <LocalAuthentication/LocalAuthentication.h>
#include <stdlib.h>
#include <string.h>

// Returns 0 when the fingerprint was confirmed. Otherwise msg explains why.
static int notabTouchID(const char *reason, char *msg, size_t size) {
	LAContext *context = [[LAContext alloc] init];
	context.localizedFallbackTitle = @""; // fingerprint only, no password button
	LAPolicy policy = LAPolicyDeviceOwnerAuthenticationWithBiometrics;
	NSError *error = nil;
	if (![context canEvaluatePolicy:policy error:&error]) {
		strlcpy(msg, error.localizedDescription.UTF8String ?: "Touch ID is not available", size);
		return 1;
	}
	dispatch_semaphore_t done = dispatch_semaphore_create(0);
	__block int result = 1;
	[context evaluatePolicy:policy
	        localizedReason:[NSString stringWithUTF8String:reason]
	                  reply:^(BOOL success, NSError *failure) {
		if (success) {
			result = 0;
		} else {
			strlcpy(msg, failure.localizedDescription.UTF8String ?: "not confirmed", size);
		}
		dispatch_semaphore_signal(done);
	}];
	dispatch_semaphore_wait(done, DISPATCH_TIME_FOREVER);
	return result;
}
*/
import "C"

import (
	"errors"
	"unsafe"
)

// touchID blocks until the user confirms with a fingerprint.
func touchID(reason string) error {
	cReason := C.CString(reason)
	defer C.free(unsafe.Pointer(cReason))
	var msg [256]C.char
	if C.notabTouchID(cReason, &msg[0], C.size_t(len(msg))) != 0 {
		return errors.New(C.GoString(&msg[0]))
	}
	return nil
}
