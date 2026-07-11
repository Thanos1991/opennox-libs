//go:build android

package sdl

import (
	"image"
	"math"
	"time"

	"github.com/veandco/go-sdl2/sdl"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/client/seat/opengl"
)

const touchUIEnabled = true

// DirectInput key numbers (see keycodes.go table).
// Nox binds the five spell slots to A S D F G by default.
const (
	dikEsc = keybind.Key(0x01)
	dikTab = keybind.Key(0x0F)
	dikI   = keybind.Key(0x17)
	dikB   = keybind.Key(0x30)
	dikA   = keybind.Key(0x1E)
	dikS   = keybind.Key(0x1F)
	dikD   = keybind.Key(0x20)
	dikF   = keybind.Key(0x21)
	dikG   = keybind.Key(0x22)
	dikX     = keybind.Key(0x2D) // drink health potion
	dikC     = keybind.Key(0x2E) // drink mana potion
	dikPause = keybind.Key(0xC5) // solo pause toggle (handled engine-side)
	dikZoom  = keybind.Key(0xC6) // render zoom toggle (handled engine-side)
)

type touchButton struct {
	label string
	key   keybind.Key // 0 => special (ATK = left mouse)
	cast  bool
	rect  image.Rectangle
	round bool
	down  bool
	tint  [3]float32 // zero => neutral
}

type touchUI struct {
	win *Window

	size image.Point // window size the layout was computed for

	buttons []*touchButton
	byFing  map[int64]*touchButton

	// virtual joystick (movement = held right mouse button in Nox)
	joyZone   image.Rectangle
	joyFinger int64
	joyActive bool
	joyBase   image.Point
	joyNub    image.Point
	joyR      int
	joyRMB    bool

	// aim finger
	aimFinger int64
	aimActive bool
	aimDownAt time.Time
	aimDown   image.Point
	aimPos    image.Point
	aimRMB    bool
	aimMoved  bool

	// double-tap auto-walk
	lastTapAt  time.Time
	lastTapPos image.Point
	autoWalk   bool
}

func newTouchUI(win *Window) *touchUI {
	return &touchUI{win: win, byFing: make(map[int64]*touchButton)}
}

func (t *touchUI) relayout(sz image.Point) {
	if t.size == sz || sz.X <= 0 || sz.Y <= 0 {
		return
	}
	t.size = sz
	w, h := float64(sz.X), float64(sz.Y)
	// keep the stick capture zone tight around its resting spot so it does
	// not swallow taps on nearby game UI
	t.joyZone = image.Rect(int(0.03*w), int(0.68*h), int(0.25*w), sz.Y)
	t.joyR = int(0.075 * h)

	btn := func(label string, key keybind.Key, cast bool, cx, cy, szf float64, round bool) *touchButton {
		s := int(szf * h / 2)
		c := image.Pt(int(cx*w), int(cy*h))
		return &touchButton{
			label: label, key: key, cast: cast, round: round,
			rect: image.Rect(c.X-s, c.Y-s, c.X+s, c.Y+s),
		}
	}
	t.buttons = []*touchButton{
		// spell slots, right edge column (Nox default binds: A S D F G)
		btn("1", dikA, false, 0.955, 0.20, 0.085, false),
		btn("2", dikS, false, 0.955, 0.31, 0.085, false),
		btn("3", dikD, false, 0.955, 0.42, 0.085, false),
		btn("4", dikF, false, 0.955, 0.53, 0.085, false),
		btn("5", dikG, false, 0.955, 0.64, 0.085, false),
		// attack (left mouse at current cursor), big, lower right
		btn("ATK", 0, true, 0.86, 0.82, 0.13, true),
		// system row, top right
		btn("ZOOM", dikZoom, false, 0.44, 0.055, 0.065, false),
		btn("PAUSE", dikPause, false, 0.53, 0.055, 0.065, false),
		btn("ESC", dikEsc, false, 0.62, 0.055, 0.065, false),
		btn("MAP", dikTab, false, 0.71, 0.055, 0.065, false),
		btn("INV", dikI, false, 0.80, 0.055, 0.065, false),
		btn("BOOK", dikB, false, 0.89, 0.055, 0.065, false),
	}
	// potion buttons, left edge above the joystick zone
	hp := btn("HP", dikX, false, 0.05, 0.30, 0.09, true)
	hp.tint = [3]float32{1, 0.25, 0.25}
	mp := btn("MP", dikC, false, 0.05, 0.42, 0.09, true)
	mp.tint = [3]float32{0.3, 0.5, 1}
	t.buttons = append(t.buttons, hp, mp)
}

func (t *touchUI) winPos(ev *sdl.TouchFingerEvent) image.Point {
	return image.Pt(int(float64(ev.X)*float64(t.size.X)), int(float64(ev.Y)*float64(t.size.Y)))
}

func (t *touchUI) buttonAt(p image.Point) *touchButton {
	for _, b := range t.buttons {
		if p.In(b.rect) {
			return b
		}
	}
	return nil
}

func (t *touchUI) HandleFinger(ev *sdl.TouchFingerEvent) {
	t.relayout(t.win.ScreenSize())
	p := t.winPos(ev)
	id := int64(ev.FingerID)
	switch ev.Type {
	case sdl.FINGERDOWN:
		t.fingerDown(id, p)
	case sdl.FINGERMOTION:
		t.fingerMove(id, p)
	case sdl.FINGERUP:
		t.fingerUp(id, p)
	}
}

func (t *touchUI) fingerDown(id int64, p image.Point) {
	if t.autoWalk {
		// any new touch cancels auto-walk
		t.win.inputEvent(&seat.MouseButtonEvent{Button: seat.MouseButtonRight, Pressed: false})
		t.autoWalk = false
	}
	if b := t.buttonAt(p); b != nil {
		t.byFing[id] = b
		b.down = true
		if b.cast {
			// attack: left-click at the current cursor position
			t.win.inputEvent(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
		} else {
			t.win.inputEvent(&seat.KeyboardEvent{Key: b.key, Pressed: true})
		}
		return
	}
	if !t.joyActive && p.In(t.joyZone) {
		t.joyActive = true
		t.joyFinger = id
		t.joyBase = p
		t.joyNub = p
		return
	}
	if !t.aimActive {
		t.aimActive = true
		t.aimFinger = id
		t.aimDownAt = time.Now()
		t.aimDown = p
		t.aimPos = p
		t.aimMoved = false
		t.aimRMB = false
		t.win.inputEvent(&seat.MouseMoveEvent{Pos: p})
		d := p.Sub(t.lastTapPos)
		if time.Since(t.lastTapAt) < 350*time.Millisecond && d.X*d.X+d.Y*d.Y < 80*80 && !t.joyRMB {
			// double tap: auto-walk toward this point (held right button),
			// persists after finger-up; next touch cancels
			t.autoWalk = true
			t.aimRMB = true
			t.win.inputEvent(&seat.MouseButtonEvent{Button: seat.MouseButtonRight, Pressed: true})
		} else {
			// plain tap: press now, release on finger-up => click (attack/interact)
			t.win.inputEvent(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
		}
		t.lastTapAt = time.Now()
		t.lastTapPos = p
	}
}

func (t *touchUI) fingerMove(id int64, p image.Point) {
	if b, ok := t.byFing[id]; ok {
		_ = b
		return
	}
	if t.joyActive && id == t.joyFinger {
		t.joyNub = p
		dx, dy := float64(p.X-t.joyBase.X), float64(p.Y-t.joyBase.Y)
		dist := math.Hypot(dx, dy)
		dead := 0.25 * float64(t.joyR)
		if dist > float64(t.joyR) { // clamp nub
			dx, dy = dx/dist*float64(t.joyR), dy/dist*float64(t.joyR)
			t.joyNub = image.Pt(t.joyBase.X+int(dx), t.joyBase.Y+int(dy))
			dist = float64(t.joyR)
		}
		if dist <= dead {
			if t.joyRMB && !t.aimActive {
				t.win.inputEvent(&seat.MouseButtonEvent{Button: seat.MouseButtonRight, Pressed: false})
				t.joyRMB = false
			}
			return
		}
		// point the cursor from screen center (player) toward the stick dir;
		// holding right mouse toward the cursor is how Nox moves
		aimR := 0.22 * float64(minInt(t.size.X, t.size.Y))
		cur := image.Pt(
			t.size.X/2+int(dx/float64(t.joyR)*aimR),
			t.size.Y/2+int(dy/float64(t.joyR)*aimR),
		)
		if !t.aimActive { // aim finger has cursor priority
			t.win.inputEvent(&seat.MouseMoveEvent{Pos: cur})
			if !t.joyRMB {
				t.win.inputEvent(&seat.MouseButtonEvent{Button: seat.MouseButtonRight, Pressed: true})
				t.joyRMB = true
			}
		}
		return
	}
	if t.aimActive && id == t.aimFinger {
		t.aimPos = p
		if !t.aimMoved {
			d := p.Sub(t.aimDown)
			if d.X*d.X+d.Y*d.Y > 32*32 {
				t.aimMoved = true
			}
		}
		t.win.inputEvent(&seat.MouseMoveEvent{Pos: p})
	}
}

func (t *touchUI) fingerUp(id int64, p image.Point) {
	if b, ok := t.byFing[id]; ok {
		delete(t.byFing, id)
		b.down = false
		if b.cast {
			t.win.inputEvent(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
		} else {
			t.win.inputEvent(&seat.KeyboardEvent{Key: b.key, Pressed: false})
		}
		return
	}
	if t.joyActive && id == t.joyFinger {
		t.joyActive = false
		if t.joyRMB {
			t.win.inputEvent(&seat.MouseButtonEvent{Button: seat.MouseButtonRight, Pressed: false})
			t.joyRMB = false
		}
		return
	}
	if t.aimActive && id == t.aimFinger {
		t.aimActive = false
		if t.autoWalk {
			// keep the right button held; walking continues until the next touch
			return
		}
		if t.aimRMB {
			t.win.inputEvent(&seat.MouseButtonEvent{Button: seat.MouseButtonRight, Pressed: false})
		} else {
			// finish the click started on finger-down
			t.win.inputEvent(&seat.MouseMoveEvent{Pos: p})
			t.win.inputEvent(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
		}
		// if the joystick is held, it re-aims the cursor on its next move
		return
	}
}

// Tick fires time-based transitions (long-press => walk toward the finger).
func (t *touchUI) Tick() {
	if t.aimActive && !t.aimRMB && !t.aimMoved && !t.joyRMB &&
		time.Since(t.aimDownAt) > 400*time.Millisecond {
		// long-press: convert the pending left click into a held right button,
		// which makes the character walk toward the finger
		t.win.inputEvent(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
		t.win.inputEvent(&seat.MouseMoveEvent{Pos: t.aimPos})
		t.win.inputEvent(&seat.MouseButtonEvent{Button: seat.MouseButtonRight, Pressed: true})
		t.aimRMB = true
	}
}

// Overlay returns the current set of overlay quads for rendering.
func (t *touchUI) Overlay() []opengl.OverlayItem {
	t.relayout(t.win.ScreenSize())
	var out []opengl.OverlayItem
	// joystick zone hint + stick
	if t.joyActive {
		out = append(out, opengl.OverlayItem{
			Rect: image.Rectangle{
				Min: t.joyBase.Sub(image.Pt(t.joyR, t.joyR)),
				Max: t.joyBase.Add(image.Pt(t.joyR, t.joyR)),
			},
			Circle: true, Color: [4]float32{1, 1, 1, 0.15},
		})
		nr := t.joyR / 3
		out = append(out, opengl.OverlayItem{
			Rect: image.Rectangle{
				Min: t.joyNub.Sub(image.Pt(nr, nr)),
				Max: t.joyNub.Add(image.Pt(nr, nr)),
			},
			Circle: true, Color: [4]float32{1, 1, 1, 0.35},
		})
	} else {
		// idle hint circle, bottom-left
		c := image.Pt(int(0.14*float64(t.size.X)), int(0.80*float64(t.size.Y)))
		out = append(out, opengl.OverlayItem{
			Rect:   image.Rectangle{Min: c.Sub(image.Pt(t.joyR, t.joyR)), Max: c.Add(image.Pt(t.joyR, t.joyR))},
			Circle: true, Color: [4]float32{1, 1, 1, 0.08},
		})
	}
	for _, b := range t.buttons {
		a := float32(0.18)
		if b.down {
			a = 0.45
		}
		col := [4]float32{1, 1, 1, a}
		if b.cast {
			col = [4]float32{1, 0.55, 0.2, a + 0.07}
		} else if b.tint != [3]float32{} {
			col = [4]float32{b.tint[0], b.tint[1], b.tint[2], a + 0.07}
		}
		out = append(out, opengl.OverlayItem{Rect: b.rect, Circle: b.round, Color: col})
		out = append(out, opengl.OverlayItem{Rect: b.rect, Label: b.label, Color: [4]float32{1, 1, 1, 0.85}})
	}
	return out
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
