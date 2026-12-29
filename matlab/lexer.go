// Package matlab has the lexer of chroma's matlab as machine code.
package matlab

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(161, image)
