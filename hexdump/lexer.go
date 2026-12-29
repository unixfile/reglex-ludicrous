// Package hexdump has the lexer of chroma's hexdump as machine code.
package hexdump

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(117, image)
