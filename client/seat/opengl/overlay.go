package opengl

import "image"

// OverlayItem is a single quad of the touch-controls overlay, in window pixels.
// If Label is set, the item renders as centered text; if Circle, as a filled
// circle fitted to Rect; otherwise as a solid rectangle.
type OverlayItem struct {
	Rect   image.Rectangle
	Circle bool
	Label  string
	Color  [4]float32
}
