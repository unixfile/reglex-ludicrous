// Package z80_assembly has the lexer of chroma's z80_assembly as machine code.
package z80_assembly

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(318, image)
