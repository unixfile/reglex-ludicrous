// Package groovy has the lexer of chroma's groovy as machine code.
package groovy

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(112, image)
