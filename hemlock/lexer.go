// Package hemlock has the lexer of chroma's hemlock as machine code.
package hemlock

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(116, image)
