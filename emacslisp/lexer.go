// Package emacslisp has the lexer of chroma's emacslisp as machine code.
package emacslisp

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(80, image)
