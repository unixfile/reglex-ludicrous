// Package scala has the lexer of chroma's scala as machine code.
package scala

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(243, image)
