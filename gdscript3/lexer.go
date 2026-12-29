// Package gdscript3 has the lexer of chroma's gdscript3 as machine code.
package gdscript3

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(94, image)
