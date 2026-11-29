package main

import "fmt"

//go is a astaticly type langauge and array is the part of it thats why arrays cannot be reseized cant reduce the size cant append and all



func main() {

	var a [2]string

	a[0] = "hello"
	a[1] = "world"

	fmt.Println(a[0], a[1])
	fmt.Println(a)

	primes := [5]int{0, 2, 3, 4, 2}
	fmt.Println(primes)
}

