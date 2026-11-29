package main

import "fmt"

type Vertex struct {
	lat, long float64
}


// var m map[string]Vertex

// func main() {
// 	m = make(map[string]Vertex)
// 	m["Bells Labs"] = Vertex{
// 		40.78435729, -74.20983,
// 	}

// 	fmt.Println(m["Bell Labs"])
// }





func main() {
	m := make(map[string]int)

	m["Answer"] = 42
	fmt.Println("The value:", m["Answer"])

	m["Answer"] = 48
	fmt.Println("The value:", m["Answer"])

	delete(m, "Answer")
	fmt.Println("The value:", m["Answer"])

	v, ok := m["Answer2"]
	fmt.Println("The value:", v, "Present?", ok)
}