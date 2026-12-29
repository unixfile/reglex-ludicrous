// Package isabelle has the lexer of chroma's isabelle as machine code.
package isabelle

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(130, image)
