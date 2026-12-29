// Package rgbasm has the lexer of chroma's rgbasm as machine code.
package rgbasm

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(234, image)
