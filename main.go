package main

import (
	"fmt"
	"player/player"
)

func main() {
	p := player.Player{}

	playerThreeNumber, err := p.SelectNumber()

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("Player Number : ")
	fmt.Println(playerThreeNumber)
}
