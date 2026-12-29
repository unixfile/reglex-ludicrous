// Package gemtext has the lexer of chroma's gemtext as machine code.
package gemtext

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(96, image)
