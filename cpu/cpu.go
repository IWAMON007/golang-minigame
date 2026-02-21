package cpu

import (
	"math/rand/v2"
)

const (
	maxNumber = 3
)

type cpu struct {
	name        string
	threeNumber [maxNumber]int
	guessNumber [maxNumber]int
}

func NewCpu() *cpu {
	return &cpu{name: "CPU"}
}

func (c *cpu) Name() string {
	return c.name
}

func (c *cpu) Number() [maxNumber]int {
	return c.threeNumber
}

func (c *cpu) GuessNumber() [maxNumber]int {
	return c.guessNumber
}

func (c *cpu) RandomSelectNumber() {
	var selectableNumber []int = []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}

	for i := range maxNumber {
		position := rand.IntN(len(selectableNumber))

		c.threeNumber[i] = selectableNumber[position]

		selectableNumber = append(selectableNumber[:position], selectableNumber[position+1:]...)
	}
}
