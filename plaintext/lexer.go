// Package plaintext has the lexer of chroma's plaintext as machine code.
package plaintext

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(204, image)
