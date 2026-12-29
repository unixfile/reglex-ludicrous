// Package topaz has the lexer of chroma's topaz as machine code.
package topaz

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(283, image)
