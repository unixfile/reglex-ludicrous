// Package ring has the lexer of chroma's ring as machine code.
package ring

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(235, image)
