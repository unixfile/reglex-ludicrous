// Package dax has the lexer of chroma's dax as machine code.
package dax

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(66, image)
