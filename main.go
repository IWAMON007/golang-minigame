package main

import (
	"fmt"
	"player/player"
)

func main() {
	p := player.NewPlayer()

	// 戻り値を削減
	err := p.SelectNumber()

	if err != nil {
		fmt.Println(err)
		return
	}

	// スッキリ
	p.ShowNumber()
}
