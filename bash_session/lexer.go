// Package bash_session has the lexer of chroma's bash_session as machine code.
package bash_session

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(26, image)
