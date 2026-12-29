// Package properties has the lexer of chroma's properties as machine code.
package properties

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(216, image)
