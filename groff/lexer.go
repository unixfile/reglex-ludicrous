// Package groff has the lexer of chroma's groff as machine code.
package groff

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(111, image)
