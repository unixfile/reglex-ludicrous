// Package core has the lexer of chroma's core as machine code.
package core

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(58, image)
