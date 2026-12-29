// Package r has the lexer of chroma's r as machine code.
package r

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(226, image)
