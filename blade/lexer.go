// Package blade has the lexer of chroma's blade as machine code.
package blade

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(31, image)
