package main

import "fmt"

func main() {
	// sisipkan 88 setelah 66
	scores := []int{50, 66, 75, 20, 32, 90}

	var index int
	target := 66
	// var final []int

	for i := range len(scores) {
		if scores[i] == target {
			// scores = slices.Insert(scores, i+1, 88)
			index = i + 1
		}
	}

	var awal = make([]int, index)
	var akhir = make([]int, len(scores)-index)
	// fmt.Println("len scores", len(scores))
	// var akhir = make([]int, len(scores)+1)

	copy(awal, scores[:index])
	awal = append(awal, 88)
	fmt.Println("awal: ", awal)
	copy(akhir, scores[index:])
	fmt.Println("akhir: ", akhir)

	final := append(awal, akhir...)
	fmt.Println(final)
	// copy(akhir, scores[i+1: ])
	// fmt.Println("scores: ", scores)
	// fmt.Println("akhir: ", akhir)

}
