//go:build !android

package sdl

import (
	"github.com/veandco/go-sdl2/sdl"

	"github.com/opennox/libs/client/seat/opengl"
)

const touchUIEnabled = false

type touchUI struct{}

func newTouchUI(win *Window) *touchUI                    { return nil }
func (t *touchUI) HandleFinger(ev *sdl.TouchFingerEvent) {}
func (t *touchUI) Tick()                                 {}
func (t *touchUI) Overlay() []opengl.OverlayItem         { return nil }
