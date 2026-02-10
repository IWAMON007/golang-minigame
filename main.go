package main

import (
	"fmt"
	"player/player"
)

func main() {
	// このままでは、undefined: player.Playerとなる
	p := player.Player{}

	playerThreeNumber, err := selectNumber()

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("Player Number : ")
	fmt.Println(playerThreeNumber)
}
