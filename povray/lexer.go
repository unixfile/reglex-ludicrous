// Package povray has the lexer of chroma's povray as machine code.
package povray

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(210, image)
