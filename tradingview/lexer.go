// Package tradingview has the lexer of chroma's tradingview as machine code.
package tradingview

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(284, image)
