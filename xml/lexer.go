// Package xml has the lexer of chroma's xml as machine code.
package xml

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(313, image)
