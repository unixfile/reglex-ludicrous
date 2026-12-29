// Package chaiscript has the lexer of chroma's chaiscript as machine code.
package chaiscript

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(49, image)
