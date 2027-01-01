//go:build android

package main

/*
#cgo LDFLAGS: -landroid
#include <android/sensor.h>
#include <android/looper.h>

static ASensorEventQueue* tiltQ = NULL;

static int tiltStart() {
	ASensorManager* m = ASensorManager_getInstance();
	if (!m) return -1;
	const ASensor* a = ASensorManager_getDefaultSensor(m, ASENSOR_TYPE_ACCELEROMETER);
	if (!a) return -2;
	ALooper* l = ALooper_prepare(ALOOPER_PREPARE_ALLOW_NON_CALLBACKS);
	tiltQ = ASensorManager_createEventQueue(m, l, 1, NULL, NULL);
	if (!tiltQ) return -3;
	ASensorEventQueue_enableSensor(tiltQ, a);
	ASensorEventQueue_setEventRate(tiltQ, a, 33333);
	return 0;
}

static int tiltPoll(float* out) {
	int events, got = 0;
	void* data;
	while (ALooper_pollOnce(0, NULL, &events, &data) >= 0) {
		ASensorEvent e;
		while (tiltQ && ASensorEventQueue_getEvents(tiltQ, &e, 1) > 0) {
			if (e.type == ASENSOR_TYPE_ACCELEROMETER) {
				out[0] = e.acceleration.x;
				out[1] = e.acceleration.y;
				got = 1;
			}
		}
	}
	return got;
}
*/
import "C"

import (
	"runtime"
	"sync"
	"time"
)

var (
	tiltMu   sync.Mutex
	tiltAX   float32
	tiltAY   float32 = 9.8
	tiltOnce sync.Once
)

// startTilt begins reading the accelerometer on a locked OS thread
// (ALooper and sensor queues are thread-local).
// ponytail: sensor never stops once started; add disable-on-destroy if battery complaints
func startTilt() {
	tiltOnce.Do(func() {
		go func() {
			runtime.LockOSThread()
			if C.tiltStart() != 0 {
				return
			}
			var out [2]C.float
			for {
				if C.tiltPoll(&out[0]) == 1 {
					tiltMu.Lock()
					tiltAX, tiltAY = float32(out[0]), float32(out[1])
					tiltMu.Unlock()
				}
				time.Sleep(33 * time.Millisecond)
			}
		}()
	})
}

// tiltGravity returns the latest accelerometer x,y (device axes, m/s^2).
func tiltGravity() (float32, float32) {
	tiltMu.Lock()
	defer tiltMu.Unlock()
	return tiltAX, tiltAY
}
