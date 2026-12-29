// Package vala has the lexer of chroma's vala as machine code.
package vala

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(300, image)
