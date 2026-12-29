// Package reasonml has the lexer of chroma's reasonml as machine code.
package reasonml

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(230, image)
