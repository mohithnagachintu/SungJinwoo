package main

func newCard() string {
	return "Five of Diamonds"
}

func main() {

	// var card string = "Ace of Spades"
	// card := "Ace of Spades"

	// card := newCard()
	// := ---- only for new variables
	// fmt.Println(card)
	// card = "Five of Diamonds"
	// fmt.Println(card)

	// cards := deck{newCard(), "Ace of Diamonds"}
	// fmt.Println(cards)
	// cards = append(cards, "King of Hearts")
	// fmt.Println(cards)

	// cards := newDeck()
	// cards.print()

	// hand, remaining := deal(cards, 5)
	// hand.print()
	// fmt.Println("--------")
	// remaining.print()

	// fmt.Println(cards.toString())

	// err := cards.saveToFile("cards.txt")
	// if err != nil {
	// 	fmt.Println("Error saving to file:", err)
	// }

	newDeck := newDeckFromFile("cards.txt")
	// newDeck.print()
	newDeck.shuffle()
	newDeck.print()
}
