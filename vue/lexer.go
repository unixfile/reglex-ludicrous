// Package vue has the lexer of chroma's vue as machine code.
package vue

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(307, image)
