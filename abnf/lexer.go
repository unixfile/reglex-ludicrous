// Package abnf has the lexer of chroma's abnf as machine code.
package abnf

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(2, image)
