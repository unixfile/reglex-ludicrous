// Package plutus_core has the lexer of chroma's plutus_core as machine code.
package plutus_core

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(206, image)
