package main

import (
	"os"
	"testing"
)

func TestNewDeck(t *testing.T) {
	cards := newDeck()
	if len(cards) != 52 {
		t.Errorf("Expected deck length of 52, but got %d", len(cards))
	}

	if cards[0] != "Ace of Spades" {
		t.Errorf("Expected first card to be 'Ace of Spades', but got '%s'", cards[0])
	}

	if cards[len(cards)-1] != "King of Clubs" {
		t.Errorf("Expected last card to be 'King of Clubs', but got '%s'", cards[len(cards)-1])
	}
}

func TestSaveToDeckAndNewDeckTestFromFile(t *testing.T) {
	fileName := "_decktesting"
	os.Remove(fileName)

	cards := newDeck()
	cards.saveToFile(fileName)

	loadedCards := newDeckFromFile(fileName)

	if len(loadedCards) != 52 {
		t.Errorf("Expected deck length of 52, but got %d", len(loadedCards))
	}

	if loadedCards[0] != "Ace of Spades" {
		t.Errorf("Expected first card to be 'Ace of Spades', but got '%s'", loadedCards[0])
	}

	if loadedCards[len(loadedCards)-1] != "King of Clubs" {
		t.Errorf("Expected last card to be 'King of Clubs', but got '%s'", loadedCards[len(loadedCards)-1])
	}

	os.Remove(fileName)
}
