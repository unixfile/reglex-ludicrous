// Package meson has the lexer of chroma's meson as machine code.
package meson

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(164, image)
