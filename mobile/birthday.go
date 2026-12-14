package main

import (
	"image/color"
	"math"
	"math/rand"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

// Easter egg: touch brightness 29 (29/12, a birthday), then — any time
// after, no deadline — hold it on 12 for 2 seconds: the screen fills with
// hearts, fireworks and a wish. Passing through 12 mid-drag doesn't count;
// it must sit there.

func (u *ui) eggAt(v int) {
	if v == 29 {
		u.eggArmed = true
		u.eggStop()
		return
	}
	if !u.eggArmed {
		return
	}
	if v != 12 {
		u.eggStop()
		return
	}
	if u.eggT == nil {
		u.eggT = time.AfterFunc(2*time.Second, func() {
			fyne.Do(func() {
				u.eggArmed, u.eggT = false, nil
				u.birthday()
			})
		})
	}
}

func (u *ui) eggStop() {
	if u.eggT != nil {
		u.eggT.Stop()
		u.eggT = nil
	}
}

var heartPinks = []color.NRGBA{
	{0xF3, 0x8B, 0xA8, 0xFF}, {0xF4, 0x72, 0xB6, 0xFF},
	{0xFB, 0x92, 0x3C, 0xFF}, {0xFF, 0xD7, 0x00, 0xFF},
	{0xCB, 0xA6, 0xF7, 0xFF}, {0xFF, 0xFF, 0xFF, 0xFF},
}

type heart struct {
	t     *canvas.Text
	x, vy float64
	sway  float64
}

type spark struct {
	c          *canvas.Circle
	cx, cy     float64
	angle, vel float64
	born       float64 // seconds into the show this burst fires
}

// birthday plays a ~9s full-screen overlay: rising hearts, staggered
// firework bursts, and the wish in the middle. Raw canvas objects don't
// capture taps, so the app stays usable underneath.
func (u *ui) birthday() {
	size := u.win.Canvas().Size()
	w, h := float64(size.Width), float64(size.Height)
	fx := u.fx
	fx.RemoveAll()

	// the wish
	line1 := canvas.NewText("HAPPY BIRTHDAY", color.NRGBA{0xF3, 0x8B, 0xA8, 0xFF})
	line1.TextSize = 30
	line1.TextStyle.Bold = true
	line2 := canvas.NewText("sweetheart ♥", color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF})
	line2.TextSize = 22
	for i, t := range []*canvas.Text{line1, line2} {
		// no Alignment: in a layout-less container the text box has zero
		// size, and center alignment then draws the glyphs around the
		// position instead of from it — size the box and place it instead
		ts := t.MinSize()
		t.Resize(ts)
		t.Move(fyne.NewPos(float32(w/2)-ts.Width/2, float32(h*0.38)+float32(i)*40))
		fx.Add(t)
	}

	// hearts, rising from below at varied speed with a sway
	hearts := make([]*heart, 26)
	for i := range hearts {
		t := canvas.NewText("♥", heartPinks[rand.Intn(len(heartPinks))])
		t.TextSize = float32(14 + rand.Intn(26))
		hr := &heart{t: t, x: rand.Float64() * w, vy: 40 + rand.Float64()*90, sway: rand.Float64() * math.Pi * 2}
		t.Move(fyne.NewPos(float32(hr.x), float32(h+rand.Float64()*h)))
		hearts[i] = hr
		fx.Add(t)
	}

	// fireworks: staggered bursts of radiating dots
	var sparks []*spark
	for b := 0; b < 6; b++ {
		cx, cy := w*(0.15+0.7*rand.Float64()), h*(0.1+0.35*rand.Float64())
		col := heartPinks[rand.Intn(len(heartPinks))]
		for i := 0; i < 14; i++ {
			c := canvas.NewCircle(col)
			c.Resize(fyne.NewSize(5, 5))
			c.Hide()
			sp := &spark{c: c, cx: cx, cy: cy,
				angle: float64(i) / 14 * 2 * math.Pi, vel: 90 + rand.Float64()*120,
				born: float64(b) * 1.3}
			sparks = append(sparks, sp)
			fx.Add(c)
		}
	}
	fx.Show()
	fx.Refresh()

	gen := u.viewGen
	go func() {
		const dur, fps = 9.0, 30
		tick := time.NewTicker(time.Second / fps)
		defer tick.Stop()
		start := time.Now()
		for range tick.C {
			el := time.Since(start).Seconds()
			done := el > dur
			fyne.Do(func() {
				if done || u.viewGen != gen {
					fx.RemoveAll()
					fx.Hide()
					return
				}
				for _, hr := range hearts {
					p := hr.t.Position()
					y := float64(p.Y) - hr.vy/fps
					if y < -40 { // recycle at the bottom
						y = h + 20
					}
					x := hr.x + 14*math.Sin(hr.sway+el*2)
					hr.t.Move(fyne.NewPos(float32(x), float32(y)))
				}
				for _, sp := range sparks {
					age := el - sp.born
					switch {
					case age < 0 || age > 1.2:
						sp.c.Hide()
					default:
						sp.c.Show()
						r := sp.vel * age
						sp.c.Move(fyne.NewPos(
							float32(sp.cx+r*math.Cos(sp.angle))-2,
							float32(sp.cy+r*math.Sin(sp.angle)+30*age*age)-2)) // slight gravity
						a := uint8(255 * (1 - age/1.2))
						col := sp.c.FillColor.(color.NRGBA)
						col.A = a
						sp.c.FillColor = col
					}
				}
				fx.Refresh()
			})
			if done {
				return
			}
		}
	}()
}
