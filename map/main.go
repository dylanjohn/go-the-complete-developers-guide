package main

import "fmt"

func main() {
	// color := make(map[int]string)
	// color[10] = "#ff0000"
	// delete(color, 10)

	color := map[string]string{
		"red":   "#ff0000",
		"green": "#00ff00",
		"blue":  "#0000ff",
	}

	printMap(color)
}

func printMap(c map[string]string) {
	for color, hex := range c {
		fmt.Println(color, hex)
	}
}
