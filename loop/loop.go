package main

import "fmt"

func sum(x float64) float64 {
	for i := 1; i < 10; i++ {
		x += 1
	}
	return x
}

// func main() {
// 	fmt.Println(sum(1))
// }

// func main() {
// 	var sum2 int
// 	for i := 0; i <= 100; i++ {
// 		sum2 += i
// 	}
// 	fmt.Println(sum2)
// }

func main(){
	var sum3 int
	var i int
	for i<=100{
		sum3 += i
		i++
	}
	fmt.Println(sum3)
}
