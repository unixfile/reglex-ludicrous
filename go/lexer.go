// Package golexer has the lexer of chroma's go as machine code.
package golexer

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(106, image)
