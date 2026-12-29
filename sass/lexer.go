// Package sass has the lexer of chroma's sass as machine code.
package sass

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(242, image)
