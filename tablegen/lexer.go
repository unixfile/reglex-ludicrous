// Package tablegen has the lexer of chroma's tablegen as machine code.
package tablegen

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(270, image)
