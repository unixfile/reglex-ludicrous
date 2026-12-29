// Package janet has the lexer of chroma's janet as machine code.
package janet

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(133, image)
