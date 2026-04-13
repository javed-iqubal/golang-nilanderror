package main

import "fmt"

func A() {
	fmt.Println("A->Start")
	// defer func() {
	// 	if err := recover(); err != nil {
	// 		fmt.Println("recovered panic")
	// 	}

	// }()
	B()
	fmt.Println("A->End")
}

func B() {

	fmt.Println("B->Start")
	// defer func() {
	// 	if err := recover(); err != nil {
	// 		fmt.Println("recovered panic")
	// 	}

	// }()
	C()
	fmt.Println("B->End")

}

func C() {
	// fmt.Println("C->Start")
	//defer println("defer function in C")
	defer func() {
		if err := recover(); err != nil {
			fmt.Println("recovered panic")
		}

	}()
	panic("something bad happened")
	// fmt.Println("C->End")	// unrechable code
}

func main() {

	A()
}
