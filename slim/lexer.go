// Package slim has the lexer of chroma's slim as machine code.
package slim

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(250, image)
