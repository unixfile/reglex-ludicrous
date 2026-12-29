// Package rst has the lexer of chroma's rst as machine code.
package rst

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(238, image)
