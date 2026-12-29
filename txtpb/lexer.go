// Package txtpb has the lexer of chroma's txtpb as machine code.
package txtpb

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(290, image)
