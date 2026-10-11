package main

import (
	"fmt"
	"io"
	"os"
)

// type bot interface {
// 	getGreeting() string
// }

// type englishBot struct{}
// type spanishBot struct{}

// func (eb englishBot) getGreeting() string {
// 	return "Hello!"
// }

// func (sb spanishBot) getGreeting() string {
// 	return "¡Hola!"
// }

// func printGreeting(b bot) {
// 	fmt.Println(b.getGreeting())
// }

// func main() {
// 	eb := englishBot{}
// 	sb := spanishBot{}
// 	printGreeting(eb)
// 	printGreeting(sb)
// }

// Assignment - 2

// type square struct {
// 	sideLength float64
// }

// type triangle struct {
// 	height float64
// 	base   float64
// }

// type shape interface {
// 	area() float64
// }

// func (s square) area() float64 {
// 	return s.sideLength * s.sideLength
// }

// func (t triangle) area() float64 {
// 	return 0.5 * t.base * t.height
// }

// func printArea(s shape) float64 {
// 	return s.area()
// }

// func main() {
// 	sq := square{sideLength: 4}
// 	tr := triangle{base: 3, height: 6}

// 	fmt.Println(printArea(sq))
// 	fmt.Println(printArea(tr))
// }

// Assignment - 3
func main() {
	fileName := os.Args[1]
	// fmt.Println(fileName)
	file, err := os.Open(fileName)
	if err != nil {
		fmt.Println("Error: ", err)
		os.Exit(1)
	}
	io.Copy(os.Stdout, file)
}
