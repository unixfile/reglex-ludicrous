// Package viml has the lexer of chroma's viml as machine code.
package viml

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(306, image)
