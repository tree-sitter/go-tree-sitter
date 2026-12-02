// Package tree_sitter provides Go bindings for the Tree-sitter parsing library.
//
// The test suite contains [runnable examples] of the public API.
//
// [runnable examples]: https://github.com/tree-sitter/go-tree-sitter#running-the-tests
package tree_sitter

/*
#cgo CFLAGS: -Iinclude -Isrc -std=c11 -D_POSIX_C_SOURCE=200112L -D_DEFAULT_SOURCE
#include <tree_sitter/api.h>
#include "lib.c" // <- This is needed to build the C library from the C source code, but cannot be included in files that have other declarations.
*/
import "C"
