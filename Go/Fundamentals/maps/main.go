package main

import (
	"fmt"
	"strings"
)

func main() {
	colors := map[string]string{
		"red":   "#ff0000",
		"green": "#00ff00",
		"blue":  "#0000ff",
	}
	// var colors map[string]string;
	// colors := make(map[string]string)

	colors["white"] = "#ffffff"
	colors["black"] = "#000000"
	printMap(colors)
	println(strings.Repeat("-", 100))
	delete(colors, "white")
	printMap(colors)

}

func printMap(c map[string]string) {
	for key, value := range c {
		fmt.Printf("Hex code for %s: %s\n", key, value)
	}
}
