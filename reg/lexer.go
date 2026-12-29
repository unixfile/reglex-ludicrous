// Package reg has the lexer of chroma's reg as machine code.
package reg

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(231, image)
