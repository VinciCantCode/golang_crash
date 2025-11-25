package main

import (
	"fmt"
	"math"
)

func sqrt(x float64) string {
	if x < 0 {
		return sqrt(-x) + "i"
	}
	return fmt.Sprint(math.Sqrt(x))
}

func pow(x, y, z float64) float64 {
	if v := math.Pow(x, y); v < z {
		return v
	}
	return z
}

func pow2(x, y, z float64) (float64, string) {
	if v := math.Pow(x, y); v < z {
		return v, "is smaller"
	} else {
		fmt.Printf("%g >= %g\n", v, z)
	}
	return z, "is bigger"
}

func main() {
	// fmt.Println(sqrt(2), sqrt(-4))
	// fmt.Println(pow(3,2,10))
	// fmt.Println(pow(3,3,20))
	fmt.Println(pow2(3, 2, 10))
	fmt.Println(pow2(3, 3, 20))
}
