// Package angular2 has the lexer of chroma's angular2 as machine code.
package angular2

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(10, image)
