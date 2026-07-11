//go:build android

package opengl

/*
#include <GLES2/gl2.h>
*/
import "C"

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/noximage"
)

func (win *Window) NewSurface(sz image.Point, filter bool) seat.Surface {
	s := &Surface{win: win, sz: sz}
	C.glGenTextures(1, &s.tex)
	C.glBindTexture(C.GL_TEXTURE_2D, s.tex)
	C.glTexParameteri(C.GL_TEXTURE_2D, C.GL_TEXTURE_WRAP_S, C.GL_CLAMP_TO_EDGE)
	C.glTexParameteri(C.GL_TEXTURE_2D, C.GL_TEXTURE_WRAP_T, C.GL_CLAMP_TO_EDGE)
	if filter {
		C.glTexParameteri(C.GL_TEXTURE_2D, C.GL_TEXTURE_MIN_FILTER, C.GL_LINEAR)
		C.glTexParameteri(C.GL_TEXTURE_2D, C.GL_TEXTURE_MAG_FILTER, C.GL_LINEAR)
	} else {
		C.glTexParameteri(C.GL_TEXTURE_2D, C.GL_TEXTURE_MIN_FILTER, C.GL_NEAREST)
		C.glTexParameteri(C.GL_TEXTURE_2D, C.GL_TEXTURE_MAG_FILTER, C.GL_NEAREST)
	}
	// GLES2 has no BGRA/1555_REV upload path, so frames are converted to RGBA8888
	s.rgba = make([]byte, sz.X*sz.Y*4)
	C.glTexImage2D(C.GL_TEXTURE_2D, 0, C.GL_RGBA, C.GLsizei(sz.X), C.GLsizei(sz.Y), 0, C.GL_RGBA, C.GL_UNSIGNED_BYTE, nil)
	return s
}

type Surface struct {
	win  *Window
	sz   image.Point
	tex  C.GLuint
	rgba []byte
}

func (s *Surface) Size() image.Point {
	return s.sz
}

// convert expands ARGB1555 (A:15, R:14-10, G:9-5, B:4-0) into RGBA8888.
// Alpha is forced opaque: the game's final frame is always fully drawn.
func (s *Surface) convert(pix []uint16) {
	out := s.rgba
	for i, p := range pix {
		r := byte(p >> 10 & 0x1F)
		g := byte(p >> 5 & 0x1F)
		b := byte(p & 0x1F)
		out[i*4+0] = r<<3 | r>>2
		out[i*4+1] = g<<3 | g>>2
		out[i*4+2] = b<<3 | b>>2
		out[i*4+3] = 0xFF
	}
}

var updDebug struct {
	n    int
	csum uint32
}

func (s *Surface) Update(img *noximage.Image16) {
	if s.sz != img.Size() {
		panic("invalid image size")
	}
	s.convert(img.Pix)
	C.glBindTexture(C.GL_TEXTURE_2D, s.tex)
	C.glTexSubImage2D(C.GL_TEXTURE_2D, 0, 0, 0, C.GLsizei(s.sz.X), C.GLsizei(s.sz.Y), C.GL_RGBA, C.GL_UNSIGNED_BYTE, unsafe.Pointer(&s.rgba[0]))
	if err := C.glGetError(); err != 0 {
		s.win.log.Error("glTexSubImage2D", "err", int(err), "tex", uint32(s.tex), "sz", s.sz)
	}
	updDebug.n++
	if updDebug.n%120 == 0 {
		var sum uint32
		for _, p := range img.Pix[:256] {
			sum += uint32(p)
		}
		mid := len(img.Pix) / 2
		for _, p := range img.Pix[mid : mid+256] {
			sum += uint32(p)
		}
		if sum != updDebug.csum {
			s.win.log.Info("frame content changing", "tex", uint32(s.tex), "csum", sum)
		} else {
			s.win.log.Info("frame content STATIC", "tex", uint32(s.tex), "csum", sum)
		}
		updDebug.csum = sum
	}
}

func (s *Surface) Draw(vp image.Rectangle) {
	C.glViewport(C.GLint(vp.Min.X), C.GLint(vp.Min.Y), C.GLsizei(vp.Dx()), C.GLsizei(vp.Dy()))
	C.glActiveTexture(C.GL_TEXTURE0)
	C.glBindTexture(C.GL_TEXTURE_2D, s.tex)
	C.glUseProgram(s.win.prog)
	s.win.bindAttrs()
	C.glDrawElements(C.GL_TRIANGLES, 6, C.GL_UNSIGNED_SHORT, nil)
	if err := C.glGetError(); err != 0 {
		s.win.log.Error("glDrawElements", "err", int(err), "tex", uint32(s.tex), "vp", vp)
	}
}

func (s *Surface) Destroy() {
	C.glDeleteTextures(1, &s.tex)
	s.tex = 0
	s.win = nil
	s.rgba = nil
}
