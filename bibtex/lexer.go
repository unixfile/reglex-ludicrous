// Package bibtex has the lexer of chroma's bibtex as machine code.
package bibtex

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(29, image)
