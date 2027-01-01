// Alternate home layouts: "capsule" (lava-lamp dimmer, mockup 4) and
// "tiles" (painted device grid, mockup 5). Picked in the themes sheet,
// stored in Fyne preferences — the shared engine config stays untouched.
package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"Lumina/core"
)

const layoutPrefKey = "layout" // classic | capsule | tiles

func (u *ui) layoutPref() string {
	return u.app.Preferences().StringWithFallback(layoutPrefKey, "classic")
}

// lighten blends a color toward white; darkInk picks readable text on a tint.
func lighten(c color.NRGBA, f float64) color.NRGBA {
	l := func(v uint8) uint8 { return uint8(float64(v) + (255-float64(v))*f) }
	return color.NRGBA{R: l(c.R), G: l(c.G), B: l(c.B), A: 0xFF}
}

// blendBG mixes a color into the theme ground at the given strength and
// returns it OPAQUE — translucent cards over the aura glow read washed out.
func blendBG(c color.NRGBA, a uint8) color.NRGBA {
	f := float64(a) / 255
	mix := func(x, y uint8) uint8 { return uint8(float64(x)*f + float64(y)*(1-f)) }
	return color.NRGBA{R: mix(c.R, colBGDeep.R), G: mix(c.G, colBGDeep.G), B: mix(c.B, colBGDeep.B), A: 0xFF}
}

func tileInk(c color.NRGBA) color.NRGBA {
	if 0.299*float64(c.R)+0.587*float64(c.G)+0.114*float64(c.B) > 140 {
		return color.NRGBA{R: 0x1A, G: 0x0E, B: 0x04, A: 0xFF}
	}
	return colText
}

// ── tapZone: invisible full-area tap target ─────────────────────────

type tapZone struct {
	widget.BaseWidget
	onTap func()

	// optional vertical-drag dimmer (the lit device tile uses it)
	value    float64
	onChange func(float64)
	onEnd    func(int)
	startV   float64
	startY   float32
	dragging bool
}

func newTapZone(f func()) *tapZone {
	t := &tapZone{onTap: f}
	t.ExtendBaseWidget(t)
	return t
}

func (t *tapZone) Tapped(*fyne.PointEvent) {
	if t.onTap != nil {
		t.onTap()
	}
}

func (t *tapZone) Dragged(e *fyne.DragEvent) {
	if t.onChange == nil {
		return
	}
	if !t.dragging {
		t.dragging = true
		t.startV = t.value
		t.startY = e.Position.Y
	}
	t.value = math.Max(10, math.Min(100, t.startV+float64(t.startY-e.Position.Y)*0.5))
	t.onChange(t.value)
}

func (t *tapZone) DragEnd() {
	if !t.dragging {
		return
	}
	t.dragging = false
	if t.onEnd != nil {
		t.onEnd(int(math.Round(t.value)))
	}
}

func (t *tapZone) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(colTransparent))
}

// ── capsule: lava-lamp brightness widget ────────────────────────────

var lavaSpecs = []struct {
	xf, r         float32
	period, phase float64
}{
	{0.30, 26, 9, 0.00},
	{0.68, 17, 12, 0.35},
	{0.46, 30, 11, 0.62},
	{0.62, 11, 7, 0.82},
}

type capsule struct {
	widget.BaseWidget
	value    float64
	col      color.NRGBA
	on       bool
	onChange func(float64)
	onEnd    func(int)

	bg    *canvas.Rectangle
	water *canvas.Raster
	blobs []*canvas.Circle
	num   *canvas.Text
	sub   *canvas.Text
	anim  *fyne.Animation

	// water state
	fc, hc       color.NRGBA // fill and surface-highlight colors
	angle, angV  float64     // surface tilt spring state
	waveT, lastT float64
	img          *image.RGBA
	surf         []float64

	startV   float64
	startY   float32
	dragging bool
}

func newCapsule(val float64, col color.NRGBA, on bool, onChange func(float64), onEnd func(int)) *capsule {
	c := &capsule{value: val, col: col, on: on, onChange: onChange, onEnd: onEnd}
	c.ExtendBaseWidget(c)
	return c
}

func (c *capsule) setState(v float64, col color.NRGBA, on bool) {
	c.value, c.col, c.on = v, col, on
	c.Refresh()
}

func (c *capsule) Dragged(e *fyne.DragEvent) {
	if !c.dragging {
		c.dragging = true
		c.startV = c.value
		c.startY = e.Position.Y
	}
	h := c.Size().Height
	if h == 0 {
		return
	}
	c.value = math.Max(10, math.Min(100, c.startV+float64(c.startY-e.Position.Y)/float64(h)*110))
	c.Refresh()
	if c.onChange != nil {
		c.onChange(c.value)
	}
}

func (c *capsule) DragEnd() {
	c.dragging = false
	if c.onEnd != nil {
		c.onEnd(int(math.Round(c.value)))
	}
}

func (c *capsule) CreateRenderer() fyne.WidgetRenderer {
	c.bg = canvas.NewRectangle(blendBG(colText, 0x1E))
	c.bg.StrokeColor = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0x24}
	c.bg.StrokeWidth = 1
	c.water = canvas.NewRaster(c.drawWater)
	c.num = boldText("", 30, colText)
	c.num.Alignment = fyne.TextAlignCenter
	c.sub = monoText("BRIGHTNESS", 9, colDim)
	c.sub.Alignment = fyne.TextAlignCenter
	for range lavaSpecs {
		c.blobs = append(c.blobs, canvas.NewCircle(lighten(c.col, 0.55)))
	}

	startTilt()
	start := time.Now()
	c.anim = fyne.NewAnimation(time.Hour, func(float32) {
		t := time.Since(start).Seconds()
		s := c.Size()
		if s.Height == 0 {
			return
		}

		// water physics: spring the surface toward the gravity normal
		dt := t - c.lastT
		c.lastT = t
		if dt <= 0 || dt > 0.05 {
			dt = 0.016
		}
		ax, ay := tiltGravity()
		target := math.Atan2(-float64(ax), float64(ay))
		target = math.Max(-0.7, math.Min(0.7, target))
		c.angV += (40*(target-c.angle) - 6*c.angV) * dt
		c.angle += c.angV * dt
		c.waveT = t
		c.water.Refresh()

		fillH := float32(c.value/100) * s.Height
		top := s.Height - fillH
		for i, sp := range lavaSpecs {
			b := c.blobs[i]
			if !c.on || fillH < sp.r*2+28 {
				if b.Visible() {
					b.Hide() // guard: Hide() refreshes even when already hidden
				}
				continue
			}
			if !b.Visible() {
				b.Show()
			}
			if b.Size().Width == 0 {
				b.Resize(fyne.NewSize(sp.r*2, sp.r*2))
			}
			p := (math.Sin(2*math.Pi*(t/sp.period+sp.phase)) + 1) / 2
			lo := top + sp.r + 10
			hi := s.Height - sp.r - 12
			y := lo + float32(p)*(hi-lo)
			x := s.Width*sp.xf + float32(8*math.Sin(2*math.Pi*t/(sp.period*1.7)+sp.phase*5))
			b.Move(fyne.NewPos(x-sp.r, y-sp.r))
		}
	})
	c.anim.RepeatCount = fyne.AnimationRepeatForever
	c.anim.Start()
	return &capsuleRenderer{c: c}
}

type capsuleRenderer struct{ c *capsule }

func (r *capsuleRenderer) MinSize() fyne.Size { return fyne.NewSize(110, 240) }

func (r *capsuleRenderer) Layout(s fyne.Size) {
	c := r.c
	c.bg.Resize(s)
	c.bg.CornerRadius = s.Width / 2
	c.water.Resize(s)
	c.water.Move(fyne.NewPos(0, 0))
	c.num.Resize(fyne.NewSize(s.Width, 36))
	c.num.Move(fyne.NewPos(0, s.Height-72))
	c.sub.Resize(fyne.NewSize(s.Width, 14))
	c.sub.Move(fyne.NewPos(0, s.Height-34))
}

func (r *capsuleRenderer) Refresh() {
	c := r.c
	fc := c.col
	// numeral sits in the bottom 90pt — dark ink only once the fill covers it
	ink := colText
	if c.on && float32(c.value/100)*c.Size().Height > 90 {
		ink = tileInk(c.col)
	}
	if !c.on {
		fc = withAlpha(c.col, 0x30)
	}
	c.fc = fc
	c.hc = withAlpha(lighten(c.col, 0.45), fc.A)
	c.water.Refresh()
	for _, b := range c.blobs {
		b.FillColor = withAlpha(lighten(c.col, 0.55), 0xD0)
		b.Refresh()
	}
	c.num.Text = strconv.Itoa(int(c.value))
	c.num.Color = ink
	c.num.Refresh()
	c.sub.Color = withAlpha(ink, 0xA0)
	c.sub.Refresh()
	r.Layout(c.Size())
}

func (r *capsuleRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.c.bg, r.c.water}
	for _, b := range r.c.blobs {
		objs = append(objs, b)
	}
	return append(objs, r.c.num, r.c.sub)
}

func (r *capsuleRenderer) Destroy() { r.c.anim.Stop() }

// drawWater renders the brightness fill as water: surface tilted to stay
// level under the current gravity reading, with a slosh-driven ripple,
// clipped to the capsule's pill shape. Runs per frame on the raster.
func (c *capsule) drawWater(w, h int) image.Image {
	if c.img == nil || c.img.Rect.Dx() != w || c.img.Rect.Dy() != h {
		c.img = image.NewRGBA(image.Rect(0, 0, w, h))
		c.surf = make([]float64, w)
	}
	img := c.img
	for i := range img.Pix {
		img.Pix[i] = 0
	}
	if w == 0 || h == 0 || c.value <= 0 {
		return img
	}
	fw, fh := float64(w), float64(h)
	r, cx := fw/2, fw/2
	px := fw / 110 // device pixels per layout point
	base := fh - c.value/100*fh
	slope := math.Tan(c.angle)
	amp := math.Min(math.Abs(c.angV)*fw*0.08+fw*0.008, fw*0.06)
	for x := 0; x < w; x++ {
		c.surf[x] = base - slope*(float64(x)-cx) +
			amp*math.Sin(float64(x)/fw*9.4+c.waveT*5)
	}
	hl := 2.5 * px // surface highlight band, ~2.5pt
	for y := 0; y < h; y++ {
		fy := float64(y)
		x0, x1 := 0, w
		if fy < r || fy > fh-r {
			dy := r - fy
			if fy > fh-r {
				dy = fy - (fh - r)
			}
			half := math.Sqrt(math.Max(0, r*r-dy*dy))
			x0, x1 = int(cx-half), int(cx+half)
		}
		row := img.Pix[y*img.Stride:]
		for x := x0; x < x1; x++ {
			d := fy - c.surf[x]
			if d < 0 {
				continue
			}
			col := c.fc
			if d < hl {
				col = c.hc
			}
			a := int(col.A)
			if d < px { // soft 1pt edge on the surface
				a /= 2
			}
			o := x * 4
			row[o] = uint8(int(col.R) * a / 255)
			row[o+1] = uint8(int(col.G) * a / 255)
			row[o+2] = uint8(int(col.B) * a / 255)
			row[o+3] = uint8(a)
		}
	}
	return img
}

// ── capsule home center ─────────────────────────────────────────────

// squareBtn is a rounded quick-action tile around a tappable word.
func squareBtn(big *word, sub string) fyne.CanvasObject {
	return squareBtnT(big, monoText(strings.ToUpper(sub), 9, colDim))
}

func squareBtnT(big *word, s *canvas.Text) fyne.CanvasObject {
	rect := canvas.NewRectangle(blendBG(colText, 0x1A))
	rect.CornerRadius = 22
	rect.StrokeColor = colFaint
	rect.StrokeWidth = 1
	inner := container.NewVBox(layout.NewSpacer(),
		container.NewHBox(layout.NewSpacer(), big, layout.NewSpacer()),
		container.NewHBox(layout.NewSpacer(), s, layout.NewSpacer()),
		layout.NewSpacer())
	return container.NewGridWrap(fyne.NewSize(86, 78), container.NewStack(rect, inner))
}

func (u *ui) capsuleCenter(timerTxt fyne.CanvasObject) fyne.CanvasObject {
	c := newCapsule(u.bright, u.lightRGB(), u.power,
		func(v float64) {
			u.bright = v
			u.eggAt(int(v))
			u.aura.set(u.aura.col, v/100, u.power)
		},
		func(v int) {
			u.eggAt(v)
			u.sendPilot(fmt.Sprintf("brightness %d%%", v), map[string]interface{}{"dimming": v, "state": true})
			go u.eng.SetLastState("", v, 0)
			u.power = true
			u.showPower()
			u.refreshAura()
			c := u.caps
			if c != nil {
				c.setState(u.bright, c.col, true)
			}
		})
	u.caps = c

	u.pwWord = newWord("ON", 15, colOK, func() {
		u.togglePower()
		c.setState(u.bright, c.col, u.power)
	})
	u.showPower()
	// kelvin is meaningless while the light runs a color — show the color
	kelLabel, kelSub := u.kelvinCard()
	kel := newWord(kelLabel, 14, colAccent, func() {
		u.tab = "light"
		u.showHome()
	})
	u.kelWord = kel
	u.kelSubT = monoText(kelSub, 9, colDim)
	// tap opens the timer sheet (presets + manual) instead of blind 30m
	slpLabel := "SET"
	if s := u.countdownStr(); s != "" {
		slpLabel = s
	}
	slp := newWord(slpLabel, 14, hex(0x89B4FA), func() {
		u.tab = "timer"
		u.showHome()
	})
	squares := container.NewVBox(layout.NewSpacer(),
		squareBtn(u.pwWord, "power"), gap(10),
		squareBtnT(kel, u.kelSubT), gap(10),
		squareBtn(slp, "sleep"), layout.NewSpacer())

	// update chip in the header eats vertical room; give it back here so the
	// hero never overflows into the header (Fyne does not clip overflow)
	capH := float32(288)
	if u.updTag != "" {
		capH = 240
	}
	row := container.NewHBox(layout.NewSpacer(),
		container.NewGridWrap(fyne.NewSize(122, capH), c), gap(18), squares, layout.NewSpacer())

	u.descTxt = monoText(u.describeLight(), 9, colDim)
	u.descTxt.Alignment = fyne.TextAlignCenter

	return container.NewVBox(layout.NewSpacer(), row, gap(8), u.descTxt, timerTxt, layout.NewSpacer())
}

// ── tiles home page ─────────────────────────────────────────────────

// tilePad gives every card half the gutter on each side — uniform 10pt
// gaps inside the grid and flush-enough edges against the page padding.
func tilePad(o fyne.CanvasObject) fyne.CanvasObject {
	return container.New(layout.NewCustomPaddedLayout(5, 5, 5, 5), o)
}

// cardInner is the card's content inset, one value so text edges align
// across device tiles, group tiles, scene cards and the timer card.
func cardInner(o fyne.CanvasObject) fyne.CanvasObject {
	return container.New(layout.NewCustomPaddedLayout(12, 12, 14, 14), o)
}

func roundedCard(bg color.NRGBA, stroke color.NRGBA, minH float32) *canvas.Rectangle {
	r := canvas.NewRectangle(bg)
	r.CornerRadius = 20
	r.StrokeColor = stroke
	r.StrokeWidth = 1
	r.SetMinSize(fyne.NewSize(0, minH))
	return r
}

func (u *ui) deviceTile(name, key string) fyne.CanvasObject {
	sel := u.sel == key
	bg, stroke, ink := blendBG(colText, 0x16), colFaint, colText
	sub := "TAP TO SELECT"
	pwLabel, pwCol := "ON", colDim
	if sel {
		c := u.aura.col // live color — config persists async after a paint
		if u.power {
			bg, ink = blendBG(c, 0xE6), tileInk(c)
			stroke = withAlpha(lighten(c, 0.5), 0x80)
			sub = fmt.Sprintf("%d%% · DRAG ↕ TO DIM", int(u.bright))
			pwLabel, pwCol = "OFF", withAlpha(ink, 0xC8)
		} else {
			bg, stroke = blendBG(c, 0x30), withAlpha(c, 0x55)
			sub = "OFF"
			pwCol = colOK
		}
	}
	rect := roundedCard(bg, stroke, 118)
	nameT := boldText(strings.ToUpper(name), 14, ink)
	subT := monoText(sub, 10, withAlpha(ink, 0xB4))
	pw := newWord(pwLabel, 11, pwCol, func() {
		if u.sel != key {
			u.sel = key
		}
		u.togglePower()
		u.showHome()
	})
	inner := cardInner(container.NewVBox(
		container.NewHBox(layout.NewSpacer(), pw),
		layout.NewSpacer(), nameT, gap(3), subT))
	tz := newTapZone(func() {
		u.sel = key
		u.showHome()
	})
	if sel && u.power {
		// the lit tile is the dimmer: vertical drag, live % + glow preview
		tz.value = u.bright
		tz.onChange = func(v float64) {
			u.bright = v
			u.aura.set(u.aura.col, v/100, true)
			subT.Text = fmt.Sprintf("%d%% · DRAG ↕ TO DIM", int(v))
			subT.Refresh()
		}
		tz.onEnd = func(v int) {
			u.sendPilot(fmt.Sprintf("brightness %d%%", v), map[string]interface{}{"dimming": v, "state": true})
			go u.eng.SetLastState("", v, 0)
			u.showHome()
		}
	}
	return tilePad(container.NewStack(rect, tz, inner))
}

func (u *ui) groupTile(name string, n int) fyne.CanvasObject {
	key := "g:" + name
	sel := u.sel == key
	a := uint8(0x18)
	stroke := withAlpha(colAccent, 0x40)
	if sel {
		a = 0x3C
		stroke = withAlpha(colAccent, 0x90)
	}
	rect := roundedCard(blendBG(colAccent, a), stroke, 118)
	nameT := boldText("◇ "+strings.ToUpper(name), 14, colText)
	subT := monoText(fmt.Sprintf("GROUP · %d DEVICES", n), 10, colDim)
	tz := newTapZone(func() {
		u.sel = key
		u.showHome()
	})
	inner := cardInner(container.NewVBox(layout.NewSpacer(), nameT, gap(3), subT))
	return tilePad(container.NewStack(rect, tz, inner))
}

func (u *ui) sceneCard(name string, id int, tint color.NRGBA) fyne.CanvasObject {
	rect := roundedCard(blendBG(tint, 0x66), withAlpha(tint, 0x90), 86)
	dot := canvas.NewCircle(tint)
	marker := ""
	if id == u.lastScene {
		marker = "● "
	}
	nameT := boldText(marker+strings.ToUpper(name), 11, lighten(tint, 0.55))
	inner := cardInner(container.NewVBox(
		container.NewHBox(container.NewGridWrap(fyne.NewSize(14, 14), dot), layout.NewSpacer()),
		layout.NewSpacer(), nameT))
	tz := newTapZone(func() {
		u.lastScene = id
		u.paint(tint, strings.ToLower(name), map[string]interface{}{"sceneId": id, "state": true})
		u.showHome()
	})
	return tilePad(container.NewStack(rect, tz, inner))
}

func (u *ui) timerCard() fyne.CanvasObject {
	rect := roundedCard(blendBG(hex(0x89B4FA), 0x22), withAlpha(hex(0x89B4FA), 0x38), 64)
	title := boldText("SLEEP TIMER", 12, colText)
	sub := monoText("FADE OUT IN 30 MIN", 10, colDim)
	action := newWord("START", 11, colOK, func() {
		u.startSleep(30)
		u.showHome()
	})
	if s := u.countdownStr(); s != "" {
		sub.Text = "OFF IN " + s
		action = newWord("CANCEL", 11, colErr, func() {
			if u.timerT != nil {
				u.timerT.Stop()
			}
			u.timerEnd = time.Time{}
			u.showHome()
		})
	}
	inner := cardInner(container.NewBorder(nil, nil, nil,
		container.NewVBox(layout.NewSpacer(), action, layout.NewSpacer()),
		container.NewVBox(layout.NewSpacer(), title, gap(3), sub, layout.NewSpacer())))
	return tilePad(container.NewStack(rect, inner))
}

func (u *ui) tilesPage() fyne.CanvasObject {
	cfg := u.eng.GetConfig()
	title := boldText("MY LIGHTS", 20, colText)
	edit := newWord("EDIT", 11, colAccent, func() { u.showManage(false) })
	var head fyne.CanvasObject = container.New(layout.NewCustomPaddedLayout(0, 6, 17, 17),
		container.NewBorder(nil, nil, title, edit))
	if u.updTag != "" {
		head = container.NewVBox(head, u.updateChip(), gap(4))
	}

	grid := container.NewGridWithColumns(2)
	for _, d := range cfg.SavedDevices {
		grid.Add(u.deviceTile(d.Name, core.NormMac(d.Mac)))
	}
	for _, g := range cfg.Groups {
		grid.Add(u.groupTile(g.Name, len(g.Macs)))
	}

	sg := container.NewGridWithColumns(3)
	for _, idx := range []int{4, 0, 1} { // FIREPLACE, OCEAN, ROMANCE
		sc := scenes[idx]
		sg.Add(u.sceneCard(sc.Name, sc.ID, sc.Tint))
	}
	more := newWord("ALL 12 SCENES", 10, colAccent, func() {
		u.tab = "scenes"
		u.showHome()
	})

	// label shares the cards' inner left edge: page 12 + tile 5 = 17
	label := container.New(layout.NewCustomPaddedLayout(0, 0, 5, 5),
		monoText("SCENES", 10, colDim))
	body := container.NewVBox(grid, gap(10),
		label, gap(4), sg, container.NewCenter(more), gap(8),
		u.timerCard(), gap(10))

	bottom := container.NewStack(sheetBG(0xCC), container.NewPadded(container.NewVBox(
		gap(4), u.navRow(), container.NewCenter(u.status), gap(2))))
	topGap := float32(34)
	if u.updTag != "" {
		topGap = 16 // chip needs the room; keep the timer card above the fold
	}
	return container.NewBorder(container.NewVBox(gap(topGap), head), bottom, nil, nil,
		container.NewVScroll(container.New(layout.NewCustomPaddedLayout(4, 8, 12, 12), body)))
}

// updateChip is the one update affordance, shared by every layout: a pill
// that is visibly a button, not a caption.
func (u *ui) updateChip() fyne.CanvasObject {
	r := roundedCard(blendBG(colAccent, 0x3A), withAlpha(colAccent, 0x90), 0)
	r.CornerRadius = 16
	w := newWord(strings.ToUpper(u.updTag)+" READY — TAP TO INSTALL", 11, colAccent, u.openUpdate)
	return container.NewCenter(container.NewStack(r,
		container.New(layout.NewCustomPaddedLayout(8, 8, 18, 18), w)))
}
