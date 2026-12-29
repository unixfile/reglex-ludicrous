// Package wat has the lexer of chroma's wat as machine code.
package wat

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(308, image)
