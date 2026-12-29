// Package cap_n_proto has the lexer of chroma's cap_n_proto as machine code.
package cap_n_proto

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(43, image)
