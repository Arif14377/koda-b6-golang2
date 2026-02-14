package main

import "fmt"

type hello struct {
	world string
}

// memunculkan string "Hello World" ketika mengakses objek hello.world

func main() {
	hello := hello{world: "Hello World"}
	fmt.Println(hello.world)
}
