// Package jsonata has the lexer of chroma's jsonata as machine code.
package jsonata

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(138, image)
