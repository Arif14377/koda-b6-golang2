package main

import "fmt"

type obj struct {
	str [][][]man
}

type man struct {
	man []tech
}

type tech struct {
	tech academy
}

type academy struct {
	academy string
}

// Program untuk memunculkan string "Tech Academy" ketika mengakses objek obj.str[3][1][2].man[0].tech.academy

func main() {
	obj := obj{
		str: [][][]man{
			{}, {}, {}, {{}, {
				{}, {}, {
					man: []tech{{tech: academy{academy: "Tech Academy"}}},
				},
			}},
		},
	}
	fmt.Println(obj.str[3][1][2].man[0].tech.academy)
}
