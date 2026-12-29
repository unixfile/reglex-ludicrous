// Package puppet has the lexer of chroma's puppet as machine code.
package puppet

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(220, image)
