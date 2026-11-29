package main

import "fmt"

// struct are very usefull soemthing which we use a lot its we capitalize the very fist letter so that we can use it outside of the package 
//struct is heterogenous data type can contain diiferent data types at one time 

type Vertex struct {
	X int
	Y string	
	Z float64
}


func main(){
	fmt.Println(Vertex{1, "shivansh", 2.7374})
}