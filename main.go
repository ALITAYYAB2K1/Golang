package main

import "fmt"


func main() {
	test()
	test2()
	test3()
	loop()
}

func test() {
	var name string = "ali"
	const age int = 20
	name = "hamza"
	fmt.Println("Hello World", name , age)
}

func test2() {
	var price float64 = 10.99
	var price2 float32 = 10.99
	fmt.Println("Hello World", price, price2)
}

func test3() {
	const (
		port = 8080
		name = "ali"
	)
	fmt.Println("Hello World", port, name)
}
