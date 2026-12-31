//go:build !android

package main

// openUpdate without Android: just the browser.
func (u *ui) openUpdate() { u.openBrowser() }
