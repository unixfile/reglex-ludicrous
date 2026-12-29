// Package lateralus has the lexer of chroma's lateralus as machine code.
package lateralus

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(145, image)
