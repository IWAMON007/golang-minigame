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

	// インターフェースを使い、違うインスタンスを同じメソッドで利用
	show.ShowNumber(p)
	show.ShowNumber(c)
}
