// Package apacheconf has the lexer of chroma's apacheconf as machine code.
package apacheconf

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(12, image)
