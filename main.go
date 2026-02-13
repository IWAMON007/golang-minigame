package main

import (
	"fmt"
	"mygame/cpu"
	"mygame/player"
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

	p.ShowNumber()
}
