// Package powershell has the lexer of chroma's powershell as machine code.
package powershell

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(212, image)
