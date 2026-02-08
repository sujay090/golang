package main

import "fmt"

func main(){
	// how to declear constant 

	const name  string = "max";
	const age int = 22;
	// name = "hello" 
	println(name,age)
	// constant grouping
	const (
		port = 4000
		host = "localhost"
		debug = true
	)

	fmt.Println(port, host, debug)
}