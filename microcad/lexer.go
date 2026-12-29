// Package microcad has the lexer of chroma's microcad as machine code.
package microcad

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(166, image)
