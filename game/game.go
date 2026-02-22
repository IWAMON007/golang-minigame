package game

import (
	"fmt"
	"mygame/cpu"
	"mygame/player"
	"mygame/show"
)

type game struct {
	gameLoop bool
}

func NewGame() *game {
	return &game{gameLoop: true}
}

func (g *game) Run() {
	// インスタンス生成
	p := player.NewPlayer()
	c := cpu.NewCpu()

	// cpuの数字を選択
	c.RandomSelectNumber()

	// 自身の数字を選択
	for {
		err := p.SelectThreeNumber()
		if err == nil {
			break
		}
		fmt.Println(err)
		fmt.Println("Try again")
	}

	show.ShowNumber(p)

	// アクティブフェーズ
	for g.gameLoop {
		// playerが推測する
		for {
			err := p.SelectGuessNumber()
			if err == nil {
				break
			}
			fmt.Println(err)
			fmt.Println("Try again")
		}

		// 推測の判定
		// cpuが推測
		// 推測の判定
	}
}
