package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"time"

	"fyne.io/fyne/v2"
)

// Sideloaded APK off GitHub Releases — nothing pushes an update notice on its
// own, so this polls the repo's latest release once at launch, mirroring the
// desktop's CheckUpdate (app.go). Only release builds check: `fyne release`
// stamps Metadata().Release, so `go run` and debug APKs stay quiet.
func (u *ui) checkUpdate() {
	meta := u.app.Metadata()
	if !meta.Release {
		return
	}
	client := http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("https://api.github.com/repos/shivarchit/Lumina/releases/latest")
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return
	}
	body := json.NewDecoder(resp.Body)
	var rel releaseInfo
	if body.Decode(&rel) != nil {
		return
	}
	tag, link := pickUpdate(rel, meta.Version)
	if tag == "" {
		return
	}
	fyne.Do(func() {
		u.updTag, u.updURL = tag, link
		u.showHome()
	})
}

type releaseInfo struct {
	Tag    string `json:"tag_name"`
	URL    string `json:"html_url"`
	Assets []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

// pickUpdate returns the newer tag and the APK asset's download URL (release
// page when the asset is missing), or "" when this build is current.
func pickUpdate(rel releaseInfo, version string) (tag, link string) {
	if rel.Tag == "" || rel.Tag == "v"+version {
		return "", ""
	}
	link = rel.URL
	for _, a := range rel.Assets {
		if a.Name == "Lumina-android.apk" {
			link = a.URL
			break
		}
	}
	return rel.Tag, link
}

// openUpdate hands the APK URL to the browser; Android's downloader and
// package installer take it from there.
// ponytail: no in-app download/verify/install (needs JNI intent glue à la
// BitChord); add if the browser round-trip proves annoying.
func (u *ui) openUpdate() {
	if l, err := url.Parse(u.updURL); err == nil {
		u.app.OpenURL(l)
	}
}
