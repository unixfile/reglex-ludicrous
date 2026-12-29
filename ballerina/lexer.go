// Package ballerina has the lexer of chroma's ballerina as machine code.
package ballerina

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(24, image)
