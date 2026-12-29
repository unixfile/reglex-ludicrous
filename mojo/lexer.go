// Package mojo has the lexer of chroma's mojo as machine code.
package mojo

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(171, image)
