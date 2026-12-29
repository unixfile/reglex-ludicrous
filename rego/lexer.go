// Package rego has the lexer of chroma's rego as machine code.
package rego

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(232, image)
