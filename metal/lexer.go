// Package metal has the lexer of chroma's metal as machine code.
package metal

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(165, image)
