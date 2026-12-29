// Package d has the lexer of chroma's d as machine code.
package d

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(64, image)
