// Package tcsh has the lexer of chroma's tcsh as machine code.
package tcsh

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(274, image)
