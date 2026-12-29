// Package alloy has the lexer of chroma's alloy as machine code.
package alloy

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(8, image)
