// Package fish has the lexer of chroma's fish as machine code.
package fish

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(85, image)
