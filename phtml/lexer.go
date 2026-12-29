// Package phtml has the lexer of chroma's phtml as machine code.
package phtml

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(199, image)
