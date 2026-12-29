// Package garden has the lexer of chroma's garden as machine code.
package garden

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(91, image)
