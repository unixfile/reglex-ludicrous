// Package armasm has the lexer of chroma's armasm as machine code.
package armasm

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(17, image)
