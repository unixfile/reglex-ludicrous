// Package elm has the lexer of chroma's elm as machine code.
package elm

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(79, image)
