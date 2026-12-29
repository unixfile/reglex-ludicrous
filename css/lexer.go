// Package css has the lexer of chroma's css as machine code.
package css

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(60, image)
