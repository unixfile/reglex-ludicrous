// Package ocaml has the lexer of chroma's ocaml as machine code.
package ocaml

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(189, image)
