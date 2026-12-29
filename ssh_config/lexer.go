// Package ssh_config has the lexer of chroma's ssh_config as machine code.
package ssh_config

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(262, image)
