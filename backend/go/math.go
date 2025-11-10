package main

// #include <stdint.h>
import "C"
import "github.com/fanchann/math-napi/helper"

//export Add
func Add(a C.int32_t, b C.int32_t) C.int32_t {
	return C.int32_t(helper.Add(int32(a), int32(b)))
}

//export Sub
func Sub(a C.int32_t, b C.int32_t) C.int32_t {
	return C.int32_t(helper.Sub(int32(a), int32(b)))
}

//export Mul
func Mul(a C.int32_t, b C.int32_t) C.int32_t {
	return C.int32_t(helper.Mul(int32(a), int32(b)))
}

//export Div
func Div(a C.int32_t, b C.int32_t) C.int32_t {
	return C.int32_t(helper.Div(int32(a), int32(b)))
}

//export Mod
func Mod(a C.int32_t, b C.int32_t) C.int32_t {
	return C.int32_t(helper.Mod(int32(a), int32(b)))
}
