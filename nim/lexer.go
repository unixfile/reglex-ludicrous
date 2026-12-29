// Package nim has the lexer of chroma's nim as machine code.
package nim

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(183, image)
