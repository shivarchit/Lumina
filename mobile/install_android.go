//go:build android

package main

/*
#include <stdint.h>
#include <stdlib.h>
int64_t enqueueApk(uintptr_t jni_env, uintptr_t ctx, const char *url, const char *name);
int installDownloaded(uintptr_t jni_env, uintptr_t ctx, int64_t id);
*/
import "C"

import (
	"strings"
	"time"
	"unsafe"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
)

// curDl remembers the running/finished download so a second chip tap after
// the install-unknown-apps grant reuses the file instead of re-downloading.
var curDl int64

// tryInstall fires the installer for a finished download: 1 launched,
// 0 still downloading, -1 error.
func tryInstall(id int64) int {
	r := 0
	_ = driver.RunNative(func(c any) error {
		a, isAndroid := c.(*driver.AndroidContext)
		if !isAndroid {
			return nil
		}
		r = int(C.installDownloaded(C.uintptr_t(a.Env), C.uintptr_t(a.Ctx), C.int64_t(id)))
		return nil
	})
	return r
}

// openUpdate downloads the APK with Android's DownloadManager, then launches
// the package installer itself once the download lands. The notification tap
// is not relied on: on many OEM builds it silently does nothing because the
// install-unknown-apps grant belongs to the Downloads provider, not the app.
func (u *ui) openUpdate() {
	if !strings.HasSuffix(u.updURL, ".apk") {
		u.openBrowser() // release page link (asset missing): browser it is
		return
	}
	if curDl != 0 { // already fetched (or fetching): no second download
		switch tryInstall(curDl) {
		case 1:
			return
		case 0:
			u.setStatus("still downloading "+u.updTag, colOK)
			return
		}
		curDl = 0 // stale or failed: fetch fresh
	}
	name := "Lumina-" + u.updTag + ".apk"
	var id int64
	_ = driver.RunNative(func(c any) error {
		a, isAndroid := c.(*driver.AndroidContext)
		if !isAndroid {
			return nil
		}
		curl := C.CString(u.updURL)
		cname := C.CString(name)
		defer C.free(unsafe.Pointer(curl))
		defer C.free(unsafe.Pointer(cname))
		id = int64(C.enqueueApk(C.uintptr_t(a.Env), C.uintptr_t(a.Ctx), curl, cname))
		return nil
	})
	if id <= 0 {
		u.openBrowser()
		return
	}
	curDl = id
	u.setStatus("downloading "+u.updTag+" · installer opens when done", colOK)
	go u.watchDownload(id)
}

// watchDownload polls the DownloadManager until the APK is ready, then fires
// the installer intent. ponytail: a failed download never resolves and just
// times out quietly; query COLUMN_STATUS if that needs surfacing.
func (u *ui) watchDownload(id int64) {
	for i := 0; i < 300; i++ { // up to ~10 minutes
		time.Sleep(2 * time.Second)
		switch r := tryInstall(id); {
		case r == 1:
			return // curDl stays set: a retap after the grant reinstalls instantly
		case r < 0:
			curDl = 0
			fyne.Do(func() { u.setStatus("update failed · tap the notification instead", colErr) })
			return
		}
	}
}
