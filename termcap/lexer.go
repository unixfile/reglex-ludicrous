// Package termcap has the lexer of chroma's termcap as machine code.
package termcap

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(276, image)
