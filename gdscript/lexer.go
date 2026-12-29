// Package gdscript has the lexer of chroma's gdscript as machine code.
package gdscript

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(93, image)
