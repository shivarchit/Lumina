package main

import "testing"

func TestPickUpdate(t *testing.T) {
	rel := releaseInfo{Tag: "v0.3.0", URL: "page"}
	rel.Assets = []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	}{{"SHA256SUMS.txt", "sums"}, {"Lumina-android.apk", "apk"}}

	if tag, link := pickUpdate(rel, "0.2.0"); tag != "v0.3.0" || link != "apk" {
		t.Fatalf("want v0.3.0/apk, got %s/%s", tag, link)
	}
	if tag, _ := pickUpdate(rel, "0.3.0"); tag != "" {
		t.Fatalf("up to date must return empty tag, got %s", tag)
	}
	rel.Assets = nil
	if _, link := pickUpdate(rel, "0.2.0"); link != "page" {
		t.Fatalf("missing asset must fall back to release page, got %s", link)
	}
}
