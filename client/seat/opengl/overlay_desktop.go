//go:build !android

package opengl

import "image"

// DrawOverlay renders touch-control overlays; desktop builds have none.
func (win *Window) DrawOverlay(sz image.Point, items []OverlayItem) {}
