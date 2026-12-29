// Package html has the lexer of chroma's html as machine code.
package html

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(121, image)
