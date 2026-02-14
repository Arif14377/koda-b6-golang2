package main

import "fmt"

type fruit struct {
	fruit is
}

type is struct {
	is string
}

type favourite struct {
	favourite []fruit
}

// memunculkan string "Apple" ketika mengakses array my[0].favourite[3].fruit.is

func main() {
	my := []favourite{
		{
			favourite: []fruit{
				{}, {}, {},
				{fruit: is{is: "Apple"}},
			},
		},
	}

	fmt.Println(my[0].favourite[3].fruit.is)
}
