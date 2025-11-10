package main

/*
#include <stdlib.h>
*/
import "C"
import (
	"context"
	"encoding/json"

	"github.com/fanchann/math-napi/helper"
)

//export Login
func Login(request *C.char) *C.char {
	goReq := C.GoString(request)

	var req helper.Request
	if err := json.Unmarshal([]byte(goReq), &req); err != nil {
		res := helper.NewResponse(false, "invalid json", nil)
		return toCString(res)
	}

	resp, err := helper.Login(context.Background(), &req)
	if err != nil {
		res := helper.NewResponse(false, err.Error(), nil)
		return toCString(res)
	}

	return toCString(*resp)
}

//export Register
func Register(request *C.char) *C.char {
	goReq := C.GoString(request)

	var req helper.Request
	if err := json.Unmarshal([]byte(goReq), &req); err != nil {
		res := helper.NewResponse(false, "invalid json", nil)
		return toCString(res)
	}

	resp, err := helper.Register(context.Background(), &req)
	if err != nil {
		res := helper.NewResponse(false, err.Error(), nil)
		return toCString(res)
	}

	return toCString(*resp)
}

func toCString(resp helper.Response) *C.char {
	jsonBytes, _ := json.Marshal(resp)
	return C.CString(string(jsonBytes))
}
