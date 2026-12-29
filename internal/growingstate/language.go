// Package growingstate is a small language for tests of the runtime. Its
// external scanner can keep a state of any length, and go on after the end of
// the text.
package growingstate

/*
#cgo CFLAGS: -I${SRCDIR}/../../src -I${SRCDIR}/../../include -std=c11
typedef struct TSLanguage TSLanguage;
const TSLanguage *tree_sitter_growingstate(void);
*/
import "C"

import "unsafe"

// Language returns the language for NewLanguage.
func Language() unsafe.Pointer {
	return unsafe.Pointer(C.tree_sitter_growingstate())
}
