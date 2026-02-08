package main

// func add(a,b int)int{
// 	return a+b;
// }
//
// func getlanguages()(string,string) {
// 	return "golang","javascripts"
// }

func processIt(fn func(a int) int) {
	fn(1)
}

// func main(){
// 	// result := add(4,5)
// 	// fmt.Println(result)
// 	// lang1,lang2 := getlanguages()
// 	// fmt.Println(lang1,lang2)
// 	fn := func (a int)int  {
// 		return 2
// 	}
// 	processIt(fn)
// }
