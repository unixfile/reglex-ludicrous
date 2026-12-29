// Package applescript has the lexer of chroma's applescript as machine code.
package applescript

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(14, image)
