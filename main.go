package main

import (
	"fmt"
	"player/player"
)

func main() {
	// コンストラクタ関数で player 構造体を生成
	// player 構造体やそのフィールドはプライベートなため
	// p.threeNumber[2] = 2 のような直接操作はコンパイルエラー
	p := player.NewPlayer()

	// メソッド経由で更新
	playerThreeNumber, err := p.SelectNumber()

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("Player Number : ")
	fmt.Println(playerThreeNumber)
}
