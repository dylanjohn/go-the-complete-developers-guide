package main

import "fmt"

func main() {
	el := newElement()
	el.print()
}

type element []int

func newElement() element {
	return element{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
}

func (e element) print() {
	for i, v := range e {
		if v%2 == 0 {
			fmt.Println(i, v, "is even")
		} else {
			fmt.Println(i, v, "is odd")
		}
	}
}
