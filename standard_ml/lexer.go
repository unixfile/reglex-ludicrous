// Package standard_ml has the lexer of chroma's standard_ml as machine code.
package standard_ml

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(263, image)
