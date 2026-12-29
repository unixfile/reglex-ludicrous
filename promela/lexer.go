// Package promela has the lexer of chroma's promela as machine code.
package promela

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(214, image)
