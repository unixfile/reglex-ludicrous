// Package typoscripthtmldata has the lexer of chroma's typoscripthtmldata as machine code.
package typoscripthtmldata

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(295, image)
