package main

/*
#include <stdio.h>
static void goomba_hello() { puts("hello from cgo"); }
*/
import "C"

import "fmt"

func main() {
	C.goomba_hello()
	fmt.Println("goomba action test")
}
