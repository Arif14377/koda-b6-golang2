package main

import "fmt"

// memunculkan number 32 ketika kalkulasi num.first[1] + num.second[2]

type num struct {
	first  []int
	second []int
}

// type first struct {
// 	first []int
// }

// type second struct {
// 	second []int
// }

func main() {
	first := []int{0, 10}
	second := []int{0, 1, 22}
	num := num{first, second}
	// sum := num.first[1] + num.second[2]

	fmt.Println(num.first[1] + num.second[2])
}
