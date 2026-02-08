package main

func main() {
	// simple switch statement

	// i := 5
	// switch i {
	// case 1:
	// 	println("one")
	// case 2:
	// 	println("two")
	// case 3:
	// 	println("three")
	// default:
	// 	main2()
	// }

	// multiple condition switch

	// switch time.Now().Weekday() {
	// case time.Saturday, time.Sunday:
	// 	println("it's weekend")
	// default:
	// 	println("it's weekday")
	// }

	// type switch

	whoAmi := func(i interface{}) {
		switch v := i.(type) {
		case bool:
			println("bool")
		case int:
			println("int")
		default:
			println("unknown", v)
		}
	}
	whoAmi(true)
}

// func main2() {
// 	println("hello world")
// }
