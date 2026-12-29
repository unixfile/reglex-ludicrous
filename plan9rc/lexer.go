// Package plan9rc has the lexer of chroma's plan9rc as machine code.
package plan9rc

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(205, image)
