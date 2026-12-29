// Package pkl has the lexer of chroma's pkl as machine code.
package pkl

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(202, image)
