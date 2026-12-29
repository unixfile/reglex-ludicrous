// Package cfengine3 has the lexer of chroma's cfengine3 as machine code.
package cfengine3

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(47, image)
