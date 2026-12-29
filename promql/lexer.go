// Package promql has the lexer of chroma's promql as machine code.
package promql

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(215, image)
