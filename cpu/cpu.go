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
}

func NewCpu() *cpu {
	return &cpu{name: "CPU"}
}

// getter Go言語の場合先頭にGetはつけない
func (c *cpu) Name() string {
	return c.name
}

// getter Go言語の場合先頭にGetはつけない
func (c *cpu) Number() [maxNumber]int {
	return c.threeNumber
}

func (c *cpu) RandomSelectNumber() {
	var selectableNumber []int = []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}

	for i := range maxNumber {
		position := rand.IntN(len(selectableNumber))

		c.threeNumber[i] = selectableNumber[position]

		selectableNumber = append(selectableNumber[:position], selectableNumber[position+1:]...)
	}
}
