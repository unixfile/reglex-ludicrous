// Package vhs has the lexer of chroma's vhs as machine code.
package vhs

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(305, image)
