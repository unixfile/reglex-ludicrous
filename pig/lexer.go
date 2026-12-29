// Package pig has the lexer of chroma's pig as machine code.
package pig

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(200, image)
