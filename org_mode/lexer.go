// Package org_mode has the lexer of chroma's org_mode as machine code.
package org_mode

import "github.com/unixfile/reglex-ludicrous/internal/lud"

// Lexer is loaded when it lexes its first text.
var Lexer = lud.Register(195, image)
