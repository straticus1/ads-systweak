//go:build !darwin || !cgo

package native

func collectNative(id string) Result {
	return Result{ID: id, Status: "unavailable", Summary: "Native frameworks require a macOS build with cgo enabled."}
}
