package main

import "fmt"

func throwPanic() {

	fmt.Println("Start")
	panic("Somthing bad happened")
	fmt.Println("Somthing is going on")
	fmt.Println("End")

}

// nil pointer panic
/**
	panic: runtime error: invalid memory address or nil pointer dereference
[signal SIGSEGV: segmentation violation code=0x1 addr=0x0 pc=0x49df76]

goroutine 1 [running]:
main.NilPointerPanic()
        /home/javed/vscode-workspace/golang-nilanderror/01nilanderror/main.go:17 +0x16
main.main()
        /home/javed/vscode-workspace/golang-nilanderror/01nilanderror/main.go:23 +0xf
exit status 2
*/
func NilPointerPanic() {

	var p *int
	// var x = 10
	// p = &x
	// now this variable is not pointing any address you get panic(Equivlent to Exception in Java)

	fmt.Println(*p)
}

func main() {

	//throwPanic()
	NilPointerPanic()
}
