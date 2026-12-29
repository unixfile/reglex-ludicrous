// Package common_lisp has the lexer of chroma's common_lisp as machine code.
package common_lisp

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(56, image)
