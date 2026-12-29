// Package abap has the lexer of chroma's abap as machine code.
package abap

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(1, image)
