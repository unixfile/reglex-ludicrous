// Package lean has the lexer of chroma's lean as machine code.
package lean

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(146, image)
