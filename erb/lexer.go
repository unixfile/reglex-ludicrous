// Package erb has the lexer of chroma's erb as machine code.
package erb

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(81, image)
