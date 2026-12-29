// Package python has the lexer of chroma's python as machine code.
package python

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(221, image)
