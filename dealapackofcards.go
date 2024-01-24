package piscine

import (
	"fmt"

	"github.com/01-edu/z01"
)

func DealAPackOfCards(deck []int) {
	cards := 3
	start := 0
	for player := 1; player <= 4; player++ {
		fmt.Printf("Player %v:", player)
		for in, card := range deck {
			if in+1 > start && in+1 < (player*cards) {
				fmt.Printf(" %v,", card)
			} else if in+1 > start && in+1 <= (player*cards) {
				fmt.Printf(" %v", card)
			}
		}
		start += cards
		z01.PrintRune('\n')
	}
}
