// Package tal has the lexer of chroma's tal as machine code.
package tal

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(271, image)
