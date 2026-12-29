// Package mako has the lexer of chroma's mako as machine code.
package mako

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(155, image)
