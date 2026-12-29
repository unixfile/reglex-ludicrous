// Package io has the lexer of chroma's io as machine code.
package io

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(129, image)
