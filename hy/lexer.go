// Package hy has the lexer of chroma's hy as machine code.
package hy

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(123, image)
