// Package natural has the lexer of chroma's natural as machine code.
package natural

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(179, image)
