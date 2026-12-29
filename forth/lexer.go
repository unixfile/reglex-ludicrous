// Package forth has the lexer of chroma's forth as machine code.
package forth

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(86, image)
