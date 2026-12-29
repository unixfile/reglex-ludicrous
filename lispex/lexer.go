// Package lispex has the lexer of chroma's lispex as machine code.
package lispex

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(149, image)
