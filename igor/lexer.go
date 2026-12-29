// Package igor has the lexer of chroma's igor as machine code.
package igor

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(126, image)
