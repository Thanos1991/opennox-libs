//go:build android

package opengl

/*
#include <GLES2/gl2.h>
#include <stdlib.h>

extern GLuint gles_compile_shader(GLenum type, const char* src, char* log, int logsz, int* ok);
extern GLuint gles_link_program(GLuint vert, GLuint frag, char* log, int logsz, int* ok);
*/
import "C"

import (
	"image"
	"unsafe"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

const overlayVert = `#version 100
attribute vec2 position;
attribute vec2 texcoord;
varying vec2 Texcoord;
void main() {
	Texcoord = texcoord;
	gl_Position = vec4(position, 0.0, 1.0);
}
`

const overlayFrag = `#version 100
precision mediump float;
varying vec2 Texcoord;
uniform sampler2D tex;
uniform vec4 color;
void main() {
	gl_FragColor = texture2D(tex, Texcoord) * color;
}
`

type overlayGL struct {
	inited    bool
	prog      C.GLuint
	posAttr   C.GLuint
	texAttr   C.GLuint
	colorUni  C.GLint
	vbo       C.GLuint
	whiteTex  C.GLuint
	circleTex C.GLuint
	labels    map[string]labelTex
}

type labelTex struct {
	tex  C.GLuint
	w, h int
}

func uploadRGBA(img *image.RGBA) C.GLuint {
	var tex C.GLuint
	C.glGenTextures(1, &tex)
	C.glBindTexture(C.GL_TEXTURE_2D, tex)
	C.glTexParameteri(C.GL_TEXTURE_2D, C.GL_TEXTURE_WRAP_S, C.GL_CLAMP_TO_EDGE)
	C.glTexParameteri(C.GL_TEXTURE_2D, C.GL_TEXTURE_WRAP_T, C.GL_CLAMP_TO_EDGE)
	C.glTexParameteri(C.GL_TEXTURE_2D, C.GL_TEXTURE_MIN_FILTER, C.GL_LINEAR)
	C.glTexParameteri(C.GL_TEXTURE_2D, C.GL_TEXTURE_MAG_FILTER, C.GL_LINEAR)
	sz := img.Rect.Size()
	C.glTexImage2D(C.GL_TEXTURE_2D, 0, C.GL_RGBA, C.GLsizei(sz.X), C.GLsizei(sz.Y), 0,
		C.GL_RGBA, C.GL_UNSIGNED_BYTE, unsafe.Pointer(&img.Pix[0]))
	return tex
}

func (o *overlayGL) init(win *Window) bool {
	if o.inited {
		return true
	}
	vert, err := win.compileShader(C.GL_VERTEX_SHADER, overlayVert)
	if err != nil {
		win.log.Error("overlay vert", "err", err)
		return false
	}
	frag, err := win.compileShader(C.GL_FRAGMENT_SHADER, overlayFrag)
	if err != nil {
		win.log.Error("overlay frag", "err", err)
		return false
	}
	clog := (*C.char)(C.malloc(1024))
	defer C.free(unsafe.Pointer(clog))
	var ok C.int
	o.prog = C.gles_link_program(vert, frag, clog, 1024, &ok)
	if ok == 0 {
		win.log.Error("overlay link", "err", C.GoString(clog))
		return false
	}
	C.glUseProgram(o.prog)
	cPos := C.CString("position")
	o.posAttr = C.GLuint(C.glGetAttribLocation(o.prog, cPos))
	C.free(unsafe.Pointer(cPos))
	cTex := C.CString("texcoord")
	o.texAttr = C.GLuint(C.glGetAttribLocation(o.prog, cTex))
	C.free(unsafe.Pointer(cTex))
	cCol := C.CString("color")
	o.colorUni = C.glGetUniformLocation(o.prog, cCol)
	C.free(unsafe.Pointer(cCol))
	cSmp := C.CString("tex")
	C.glUniform1i(C.glGetUniformLocation(o.prog, cSmp), 0)
	C.free(unsafe.Pointer(cSmp))

	C.glGenBuffers(1, &o.vbo)

	// 1x1 white
	white := image.NewRGBA(image.Rect(0, 0, 1, 1))
	white.Pix[0], white.Pix[1], white.Pix[2], white.Pix[3] = 255, 255, 255, 255
	o.whiteTex = uploadRGBA(white)

	// radial-alpha circle
	const cs = 128
	circ := image.NewRGBA(image.Rect(0, 0, cs, cs))
	for y := 0; y < cs; y++ {
		for x := 0; x < cs; x++ {
			dx, dy := float64(x-cs/2)+0.5, float64(y-cs/2)+0.5
			d := dx*dx + dy*dy
			r := float64(cs / 2)
			i := (x + y*cs) * 4
			if d <= r*r {
				a := 255
				if d > (r-2)*(r-2) { // soft edge
					a = 96
				}
				circ.Pix[i], circ.Pix[i+1], circ.Pix[i+2], circ.Pix[i+3] = 255, 255, 255, uint8(a)
			}
		}
	}
	o.circleTex = uploadRGBA(circ)
	o.labels = make(map[string]labelTex)
	o.inited = true
	return true
}

func (o *overlayGL) label(s string) labelTex {
	if lt, ok := o.labels[s]; ok {
		return lt
	}
	face := basicfont.Face7x13
	w := font.MeasureString(face, s).Ceil()
	h := 13
	small := image.NewRGBA(image.Rect(0, 0, w, h))
	d := font.Drawer{Dst: small, Src: image.White, Face: face, Dot: fixed.P(0, 11)}
	d.DrawString(s)
	// scale x4 nearest for crispness at phone resolution
	const k = 4
	big := image.NewRGBA(image.Rect(0, 0, w*k, h*k))
	for y := 0; y < h*k; y++ {
		for x := 0; x < w*k; x++ {
			si := (x/k + (y/k)*w) * 4
			di := (x + y*w*k) * 4
			copy(big.Pix[di:di+4], small.Pix[si:si+4])
		}
	}
	lt := labelTex{tex: uploadRGBA(big), w: w * k, h: h * k}
	o.labels[s] = lt
	return lt
}

func (o *overlayGL) quad(sz image.Point, r image.Rectangle, tex C.GLuint, col [4]float32) {
	w, h := float32(sz.X), float32(sz.Y)
	x0 := 2*float32(r.Min.X)/w - 1
	y0 := 1 - 2*float32(r.Min.Y)/h
	x1 := 2*float32(r.Max.X)/w - 1
	y1 := 1 - 2*float32(r.Max.Y)/h
	verts := []float32{
		// pos,   uv
		x0, y0, 0, 0,
		x1, y0, 1, 0,
		x0, y1, 0, 1,
		x1, y1, 1, 1,
	}
	C.glBindBuffer(C.GL_ARRAY_BUFFER, o.vbo)
	C.glBufferData(C.GL_ARRAY_BUFFER, C.GLsizeiptr(len(verts)*4), unsafe.Pointer(&verts[0]), C.GL_DYNAMIC_DRAW)
	C.glEnableVertexAttribArray(o.posAttr)
	C.glVertexAttribPointer(o.posAttr, 2, C.GL_FLOAT, C.GL_FALSE, 4*4, unsafe.Pointer(uintptr(0)))
	C.glEnableVertexAttribArray(o.texAttr)
	C.glVertexAttribPointer(o.texAttr, 2, C.GL_FLOAT, C.GL_FALSE, 4*4, unsafe.Pointer(uintptr(2*4)))
	C.glBindTexture(C.GL_TEXTURE_2D, tex)
	C.glUniform4f(o.colorUni, C.GLfloat(col[0]), C.GLfloat(col[1]), C.GLfloat(col[2]), C.GLfloat(col[3]))
	C.glDrawArrays(C.GL_TRIANGLE_STRIP, 0, 4)
}

// DrawOverlay renders the touch-control overlay on top of the game frame.
func (win *Window) DrawOverlay(sz image.Point, items []OverlayItem) {
	if len(items) == 0 || sz.X <= 0 || sz.Y <= 0 {
		return
	}
	o := &win.overlay
	if !o.init(win) {
		return
	}
	C.glViewport(0, 0, C.GLsizei(sz.X), C.GLsizei(sz.Y))
	C.glEnable(C.GL_BLEND)
	C.glBlendFunc(C.GL_SRC_ALPHA, C.GL_ONE_MINUS_SRC_ALPHA)
	C.glUseProgram(o.prog)
	C.glActiveTexture(C.GL_TEXTURE0)
	for _, it := range items {
		switch {
		case it.Label != "":
			lt := o.label(it.Label)
			// fit label centered into rect at ~45% of its height
			rh := it.Rect.Dy() * 45 / 100
			rw := lt.w * rh / lt.h
			if rw > it.Rect.Dx()*85/100 {
				rw = it.Rect.Dx() * 85 / 100
				rh = lt.h * rw / lt.w
			}
			c := image.Pt((it.Rect.Min.X+it.Rect.Max.X)/2, (it.Rect.Min.Y+it.Rect.Max.Y)/2)
			r := image.Rect(c.X-rw/2, c.Y-rh/2, c.X+rw/2, c.Y+rh/2)
			o.quad(sz, r, lt.tex, it.Color)
		case it.Circle:
			o.quad(sz, it.Rect, o.circleTex, it.Color)
		default:
			o.quad(sz, it.Rect, o.whiteTex, it.Color)
		}
	}
	C.glDisable(C.GL_BLEND)
}
