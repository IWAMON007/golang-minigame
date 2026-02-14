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

	err := p.SelectNumber()

	if err != nil {
		fmt.Println(err)
		return
	}

	show.ShowNumber(p.GetNumber(), true)
	show.ShowNumber(c.GetNumber(), false)
}
