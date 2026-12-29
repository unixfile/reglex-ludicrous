// Package qml has the lexer of chroma's qml as machine code.
package qml

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(224, image)
