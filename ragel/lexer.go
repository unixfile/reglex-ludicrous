// Package ragel has the lexer of chroma's ragel as machine code.
package ragel

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(228, image)
