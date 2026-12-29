// Package verse has the lexer of chroma's verse as machine code.
package verse

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(303, image)
