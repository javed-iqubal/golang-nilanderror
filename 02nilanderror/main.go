package main

import (
	"fmt"
)

func safe() {

	fmt.Println("safe")

	// recover logic must be written inside  annonymous defer function
	defer func() {
		if e := recover(); e != nil {
			fmt.Println("reovered", e)
		}
	}()
	panic("somthing bad happened")
	// the code written after panic even though recovery not reachable
	// fmt.Println("your task")

}

func doSomething() {
	fmt.Println("doSomthing")
}
func main() {
	safe()
	doSomething()

}
