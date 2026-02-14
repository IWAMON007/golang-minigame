package show

import (
	"fmt"
)

const (
	maxNumber = 3
)

func ShowNumber(num [3]int, isPlayer bool) {
	if isPlayer {
		fmt.Printf("Player Number : ")
	} else {
		fmt.Printf("CPU Number : ")
	}

	for i := range num {
		fmt.Print(num[i])
	}

	fmt.Println()
}
