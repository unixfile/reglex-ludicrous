// Package crystal has the lexer of chroma's crystal as machine code.
package crystal

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(59, image)
