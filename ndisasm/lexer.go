// Package ndisasm has the lexer of chroma's ndisasm as machine code.
package ndisasm

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(180, image)
