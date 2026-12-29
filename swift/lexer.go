// Package swift has the lexer of chroma's swift as machine code.
package swift

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(267, image)
