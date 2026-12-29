// Package scheme has the lexer of chroma's scheme as machine code.
package scheme

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(245, image)
