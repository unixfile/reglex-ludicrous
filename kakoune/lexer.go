// Package kakoune has the lexer of chroma's kakoune as machine code.
package kakoune

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(142, image)
