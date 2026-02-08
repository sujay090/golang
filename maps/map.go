package main

import "fmt"

func main(){
	// creating map

	m := make(map[string]string)

	//setting an element 

	// m["name"] = "sujay pradhan"

	// fmt.Println(m["name"])
	fmt.Println(m) // empty map 

	new := map[string]string{"name":"sujay pradhan","age":"20"}
	fmt.Println(new)
}