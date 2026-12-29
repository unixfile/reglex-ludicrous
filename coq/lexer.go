// Package coq has the lexer of chroma's coq as machine code.
package coq

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(57, image)
