// Package devicetree has the lexer of chroma's devicetree as machine code.
package devicetree

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(69, image)
