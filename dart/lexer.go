// Package dart has the lexer of chroma's dart as machine code.
package dart

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(65, image)
