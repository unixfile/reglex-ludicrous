// Package systemd has the lexer of chroma's systemd as machine code.
package systemd

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(268, image)
