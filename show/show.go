package show

import (
	"fmt"
)

const (
	maxNumber = 3
)

type unit interface {
	Name() string
	Number() [maxNumber]int
	GuessNumber() [maxNumber]int
}

func ShowNumber(u unit) {
	fmt.Println()
	fmt.Printf(" --- %s  --- \n", u.Name())
	fmt.Printf("| Number : ")

	for _, n := range u.Number() {
		fmt.Print(n)
	}

	fmt.Println(" |\n --------------")
	fmt.Println()
}

func ShowGuessNumber(u unit) {
	fmt.Printf("%s: ", u.Name())

	for _, n := range u.GuessNumber() {
		fmt.Print(n)
	}

	fmt.Println()
}
