// Package ucode has the lexer of chroma's ucode as machine code.
package ucode

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(297, image)
