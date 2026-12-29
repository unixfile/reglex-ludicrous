// Package racket has the lexer of chroma's racket as machine code.
package racket

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(227, image)
