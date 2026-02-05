//go:build cgo
// +build cgo

package main

/*
#cgo CFLAGS: -I${SRCDIR}/../cpp
#cgo LDFLAGS: -L${SRCDIR}/../cpp -ltransformer -lstdc++ -lm
#include <stdlib.h>
extern char* transform_manifest_go(const char* manifest_c, int mask_scte, long long* out_len);
extern void free_manifest_go(char* p);
*/
import "C"
import (
	"unsafe"
)

func transformManifestCGO(manifest string, maskSCTE bool) string {
	cstr := C.CString(manifest)
	defer C.free(unsafe.Pointer(cstr))
	mask := 0
	if maskSCTE {
		mask = 1
	}
	var outLen C.longlong
	ptr := C.transform_manifest_go(cstr, C.int(mask), &outLen)
	if ptr == nil {
		return manifest
	}
	defer C.free_manifest_go(ptr)
	return C.GoStringN(ptr, C.int(outLen))
}
