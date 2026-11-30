//go:build windows && amd64

package main

import "math"

// putDouble gives a COM method a C double by value at place: on amd64 a
// double passes in the XMM register Go's Windows calls fill alongside the
// integer one. It says whether the method took it.
func putDouble(object *comObject, place int, value float64) bool {
	return uint32(object.call(place, uintptr(math.Float64bits(value)))) == 0
}
