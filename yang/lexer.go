// Package yang has the lexer of chroma's yang as machine code.
package yang

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(317, image)
