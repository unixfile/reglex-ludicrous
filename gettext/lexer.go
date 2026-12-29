// Package gettext has the lexer of chroma's gettext as machine code.
package gettext

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(100, image)
