// Package yaml has the lexer of chroma's yaml as machine code.
package yaml

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(315, image)
