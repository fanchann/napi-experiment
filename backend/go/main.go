package main

/*
#include <stdlib.h>
*/
import "C"
import "unsafe"

//export FreeString
func FreeString(s *C.char) {
	C.free(unsafe.Pointer(s))
}

func main() {}
