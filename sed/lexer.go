// Package sed has the lexer of chroma's sed as machine code.
package sed

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(248, image)
