// Package smalltalk has the lexer of chroma's smalltalk as machine code.
package smalltalk

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(252, image)
