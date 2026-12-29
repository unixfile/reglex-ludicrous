// Package rexx has the lexer of chroma's rexx as machine code.
package rexx

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(233, image)
