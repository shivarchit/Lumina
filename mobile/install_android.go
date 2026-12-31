//go:build android

package main

/*
#include <stdint.h>
#include <stdlib.h>
int enqueueApk(uintptr_t jni_env, uintptr_t ctx, const char *url, const char *name);
*/
import "C"

import (
	"strings"
	"unsafe"

	"fyne.io/fyne/v2/driver"
)

// openUpdate downloads the APK with Android's DownloadManager: progress in
// the notification shade, and tapping the finished download opens the
// package installer — no browser round-trip.
func (u *ui) openUpdate() {
	if !strings.HasSuffix(u.updURL, ".apk") {
		u.openBrowser() // release page link (asset missing): browser it is
		return
	}
	name := "Lumina-" + u.updTag + ".apk"
	ok := false
	_ = driver.RunNative(func(c any) error {
		a, isAndroid := c.(*driver.AndroidContext)
		if !isAndroid {
			return nil
		}
		curl := C.CString(u.updURL)
		cname := C.CString(name)
		defer C.free(unsafe.Pointer(curl))
		defer C.free(unsafe.Pointer(cname))
		ok = C.enqueueApk(C.uintptr_t(a.Env), C.uintptr_t(a.Ctx), curl, cname) == 1
		return nil
	})
	if !ok {
		u.openBrowser()
		return
	}
	u.setStatus("downloading "+u.updTag+" · tap the notification to install", colOK)
}
