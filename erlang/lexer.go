// Package erlang has the lexer of chroma's erlang as machine code.
package erlang

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(82, image)
