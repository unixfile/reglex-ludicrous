// Package tsrx has the lexer of chroma's tsrx as machine code.
package tsrx

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(286, image)
