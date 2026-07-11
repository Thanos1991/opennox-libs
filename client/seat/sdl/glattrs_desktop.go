//go:build !android

package sdl

import (
	"fmt"

	"github.com/veandco/go-sdl2/sdl"
)

func setGLAttrs() error {
	if err := sdl.GLSetAttribute(sdl.GL_CONTEXT_MAJOR_VERSION, 3); err != nil {
		return fmt.Errorf("cannot set OpenGL version: %w", err)
	}
	if err := sdl.GLSetAttribute(sdl.GL_CONTEXT_MINOR_VERSION, 3); err != nil {
		return fmt.Errorf("cannot set OpenGL version: %w", err)
	}
	if err := sdl.GLSetAttribute(sdl.GL_CONTEXT_PROFILE_CORE, 1); err != nil {
		return fmt.Errorf("cannot set OpenGL core: %w", err)
	}
	if err := sdl.GLSetAttribute(sdl.GL_CONTEXT_FORWARD_COMPATIBLE_FLAG, 1); err != nil {
		return fmt.Errorf("cannot set OpenGL forward: %w", err)
	}
	if err := sdl.GLSetAttribute(sdl.GL_DOUBLEBUFFER, 1); err != nil {
		return fmt.Errorf("cannot set OpenGL attribute: %w", err)
	}
	return nil
}

// relativeMouseAllowed reports whether pointer grab / relative mode should be
// used in fullscreen. Disabled on Android: coordinates come from touch.
const relativeMouseAllowed = true

// windowResizeAllowed reports whether SDL_SetWindowSize may be called.
const windowResizeAllowed = true
