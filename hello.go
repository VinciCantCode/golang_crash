package main

import "fmt"

const (
	Big   = 1 << 100
	Small = Big >> 99
)

func needInt(x int) int {
	return x*10 + 1
}

// int64的范围(-2^63, 2^63-1), 装不下Big

func needFloat(x float64) float64 {
	return x * 0.1
}

// float64的范围最小正数：≈ 4.94 × 10⁻³²⁴，最大值：  ≈ 1.79 × 10³⁰⁸ 所以能装下 Big

func main() {
	fmt.Println(needInt(Small))
	fmt.Println(needFloat(Big))
	fmt.Println(needFloat(Small))
}
