//go:build !android

package main

func startTilt() {}

// tiltGravity reports a level device off-android.
func tiltGravity() (float32, float32) { return 0, 9.8 }
