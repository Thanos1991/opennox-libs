//go:build android

// OpenGL ES 2.0 backend. The desktop backend requires GL 3.3 core, which is
// unavailable on Android; this variant links libGLESv2 directly (no loader)
// and uses #version 100 shaders. Kept API-compatible with the desktop Window.
package opengl

/*
#cgo android LDFLAGS: -lGLESv2

#include <GLES2/gl2.h>
#include <stdlib.h>

GLuint gles_compile_shader(GLenum type, const char* src, char* log, int logsz, int* ok) {
	GLuint s = glCreateShader(type);
	glShaderSource(s, 1, &src, NULL);
	glCompileShader(s);
	GLint st = 0;
	glGetShaderiv(s, GL_COMPILE_STATUS, &st);
	*ok = (int)st;
	if (!st) {
		glGetShaderInfoLog(s, logsz, NULL, log);
	}
	return s;
}

GLuint gles_link_program(GLuint vert, GLuint frag, char* log, int logsz, int* ok) {
	GLuint p = glCreateProgram();
	glAttachShader(p, vert);
	glAttachShader(p, frag);
	glLinkProgram(p);
	GLint st = 0;
	glGetProgramiv(p, GL_LINK_STATUS, &st);
	*ok = (int)st;
	if (!st) {
		glGetProgramInfoLog(p, logsz, NULL, log);
	}
	return p;
}
*/
import "C"

import (
	"errors"
	"fmt"
	"log/slog"
	"time"
	"unsafe"
)

const shaderVertES = `#version 100
attribute vec2 position;
attribute vec2 texcoord;
varying vec2 Texcoord;

void main()
{
	Texcoord = texcoord;
	gl_Position = vec4(position, 0.0, 1.0);
}
`

const shaderFragES = `#version 100
precision mediump float;
varying vec2 Texcoord;

uniform sampler2D tex;
uniform float gamma;

void main()
{
	vec4 c = texture2D(tex, Texcoord);
	gl_FragColor = vec4(pow(c.rgb, vec3(1.0/gamma)), c.a);
}
`

type Window struct {
	log       *slog.Logger
	vbo       C.GLuint
	ebo       C.GLuint
	prog      C.GLuint
	frag      C.GLuint
	vert      C.GLuint
	gammaAttr C.GLint
	posAttr   C.GLuint
	texAttr   C.GLuint

	frames    int
	lastFPSAt time.Time

	overlay overlayGL
}

// SetGamma sets screen gamma parameter.
func (win *Window) SetGamma(v float32) {
	C.glUseProgram(win.prog)
	C.glUniform1f(win.gammaAttr, C.GLfloat(v))
}

// Init the OpenGL ES context. Window context must be set as current by the caller.
func (win *Window) Init(log *slog.Logger) error {
	win.log = log
	win.log.Info("OpenGL ES",
		"vers", C.GoString((*C.char)(unsafe.Pointer(C.glGetString(C.GL_VERSION)))),
		"renderer", C.GoString((*C.char)(unsafe.Pointer(C.glGetString(C.GL_RENDERER)))),
		"vendor", C.GoString((*C.char)(unsafe.Pointer(C.glGetString(C.GL_VENDOR)))))
	win.lastFPSAt = time.Now()

	C.glGenBuffers(1, &win.vbo)
	C.glBindBuffer(C.GL_ARRAY_BUFFER, win.vbo)
	quad := []float32{
		// pos, tex
		-1, -1, 0, 1,
		-1, +1, 0, 0,
		+1, +1, 1, 0,
		+1, -1, 1, 1,
	}
	C.glBufferData(C.GL_ARRAY_BUFFER, C.GLsizeiptr(len(quad)*4), unsafe.Pointer(&quad[0]), C.GL_STATIC_DRAW)

	C.glGenBuffers(1, &win.ebo)
	C.glBindBuffer(C.GL_ELEMENT_ARRAY_BUFFER, win.ebo)
	// ES 2.0 has no guaranteed 32-bit index support, use 16-bit
	elems := []uint16{
		0, 1, 2,
		2, 3, 0,
	}
	C.glBufferData(C.GL_ELEMENT_ARRAY_BUFFER, C.GLsizeiptr(len(elems)*2), unsafe.Pointer(&elems[0]), C.GL_STATIC_DRAW)

	if err := win.initProgram(); err != nil {
		return err
	}
	return nil
}

func (win *Window) Close() {
	C.glDeleteProgram(win.prog)
	C.glDeleteShader(win.vert)
	C.glDeleteShader(win.frag)
	C.glDeleteBuffers(1, &win.vbo)
	C.glDeleteBuffers(1, &win.ebo)
}

func (win *Window) Clear() {
	C.glDisable(C.GL_DEPTH_TEST)
	C.glClearColor(0, 0, 0, 1)
	C.glClear(C.GL_COLOR_BUFFER_BIT)

	win.frames++
	if dt := time.Since(win.lastFPSAt); dt >= 5*time.Second {
		win.log.Info("fps", "avg", float64(win.frames)/dt.Seconds())
		win.frames = 0
		win.lastFPSAt = time.Now()
	}
}

func (win *Window) compileShader(typ C.GLenum, src string) (C.GLuint, error) {
	csrc := C.CString(src)
	defer C.free(unsafe.Pointer(csrc))
	clog := (*C.char)(C.malloc(4096))
	defer C.free(unsafe.Pointer(clog))
	var ok C.int
	s := C.gles_compile_shader(typ, csrc, clog, 4096, &ok)
	if ok == 0 {
		return 0, errors.New(C.GoString(clog))
	}
	return s, nil
}

func (win *Window) initProgram() error {
	vert, err := win.compileShader(C.GL_VERTEX_SHADER, shaderVertES)
	if err != nil {
		return fmt.Errorf("cannot compile vertex shader: %w", err)
	}
	win.vert = vert
	frag, err := win.compileShader(C.GL_FRAGMENT_SHADER, shaderFragES)
	if err != nil {
		return fmt.Errorf("cannot compile fragment shader: %w", err)
	}
	win.frag = frag

	clog := (*C.char)(C.malloc(4096))
	defer C.free(unsafe.Pointer(clog))
	var ok C.int
	prog := C.gles_link_program(vert, frag, clog, 4096, &ok)
	if ok == 0 {
		return errors.New(C.GoString(clog))
	}
	win.prog = prog

	C.glUseProgram(prog)
	cGamma := C.CString("gamma")
	win.gammaAttr = C.glGetUniformLocation(prog, cGamma)
	C.free(unsafe.Pointer(cGamma))
	cTex := C.CString("tex")
	C.glUniform1i(C.glGetUniformLocation(prog, cTex), 0)
	C.free(unsafe.Pointer(cTex))
	C.glUniform1f(win.gammaAttr, 1.0)

	cPos := C.CString("position")
	win.posAttr = C.GLuint(C.glGetAttribLocation(prog, cPos))
	C.free(unsafe.Pointer(cPos))
	cTexc := C.CString("texcoord")
	win.texAttr = C.GLuint(C.glGetAttribLocation(prog, cTexc))
	C.free(unsafe.Pointer(cTexc))
	return nil
}

// bindAttrs sets vertex attribute state; ES 2.0 has no VAOs, so this runs per draw.
func (win *Window) bindAttrs() {
	C.glBindBuffer(C.GL_ARRAY_BUFFER, win.vbo)
	C.glBindBuffer(C.GL_ELEMENT_ARRAY_BUFFER, win.ebo)
	C.glEnableVertexAttribArray(win.posAttr)
	C.glVertexAttribPointer(win.posAttr, 2, C.GL_FLOAT, C.GL_FALSE, 4*4, unsafe.Pointer(uintptr(0)))
	C.glEnableVertexAttribArray(win.texAttr)
	C.glVertexAttribPointer(win.texAttr, 2, C.GL_FLOAT, C.GL_FALSE, 4*4, unsafe.Pointer(uintptr(2*4)))
}
