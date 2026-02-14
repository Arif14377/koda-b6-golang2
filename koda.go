package main

import "fmt"

type we struct {
	are are
}

type are struct {
	the the
}

type the struct {
	best string
}

// memunculkan string "Koda" ketika mengakses objek we.are.the.best

func main() {
	the := the{best: "Koda"}
	are := are{the}
	we := we{are}
	fmt.Println(we.are.the.best)
}
