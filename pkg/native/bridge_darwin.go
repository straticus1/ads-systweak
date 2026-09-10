//go:build darwin && cgo

package native

/*
#cgo CFLAGS: -x objective-c -fobjc-arc -fblocks
#cgo LDFLAGS: -framework Foundation -framework ServiceManagement -framework NetworkExtension -framework DiskArbitration -framework IOKit -framework ApplicationServices -framework Security -framework OSLog -lEndpointSecurity
#include <stdlib.h>
char *ads_native_collect(const char *category);
*/
import "C"
import (
	"encoding/json"
	"unsafe"
)

func collectNative(id string) Result {
	c := C.CString(id)
	defer C.free(unsafe.Pointer(c))
	value := C.ads_native_collect(c)
	if value == nil {
		return Result{ID: id, Status: "unavailable", Summary: "Native collector returned no result."}
	}
	defer C.free(unsafe.Pointer(value))
	var result Result
	if err := json.Unmarshal([]byte(C.GoString(value)), &result); err != nil {
		return Result{ID: id, Status: "unavailable", Summary: err.Error()}
	}
	return result
}
