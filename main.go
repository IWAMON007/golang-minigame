package main

import (
	"fmt"
	"mygame/cpu"
	"mygame/player"
	"mygame/show"
)

func main() {
	p := player.NewPlayer()
	c := cpu.NewCpu()

	c.RandomSelectNumber()

	err := p.SelectThreeNumber()

	if err != nil {
		fmt.Println(err)
		return
	}

	err = p.SelectGuessNumber()

	if err != nil {
		fmt.Println(err)
		return
	}

	show.ShowNumber(p)
	show.ShowNumber(c)
}
