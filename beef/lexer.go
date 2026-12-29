// Package beef has the lexer of chroma's beef as machine code.
package beef

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(28, image)
