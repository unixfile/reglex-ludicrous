// Package glsl has the lexer of chroma's glsl as machine code.
package glsl

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(104, image)
