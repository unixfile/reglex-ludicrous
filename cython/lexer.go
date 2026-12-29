// Package cython has the lexer of chroma's cython as machine code.
package cython

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(63, image)
