package player

import (
	"errors"
	"fmt"
	"strconv"
)

// 先頭を小文字にすることで、プライベート設定にする
type player struct {
	threeNumber [3]int
}

// playerをプライベートに設定したので、関数で構造体を生成・取得
// コンストラクタとして作用
func NewPlayer() *player {
	return &player{}
}

// ポインタレシーバにする
// メソッドが直接、値を更新することが明確になる
func (p *player) SelectNumber() ([3]int, error) {
	var input string

	fmt.Println("----Playre----")
	fmt.Printf("Select : ")
	_, err := fmt.Scanf("%s", &input)

	if err != nil {
		// ポインタレシーバにすることで、ポインタ参照扱いになる
		// (*p).threeNumberでもいいが、省略できる
		return p.threeNumber, errors.New("入力エラーです。")
	}

	if 3 != len(input) {
		return p.threeNumber, errors.New("数値は３桁です。")
	}

	for i := range 3 {
		n, err := strconv.Atoi(string(input[i]))

		if err != nil {
			return p.threeNumber, errors.New("整数値を入力してください。")
		}

		p.threeNumber[i] = n
	}

	if err = p.checkDuplicateNumbers(); err != nil {
		return p.threeNumber, err
	}

	return p.threeNumber, nil
}

// ポインター参照にすることで、引数を省略できる。
func (p *player) checkDuplicateNumbers() error {
	for i := range 3 {
		if p.threeNumber[i%3] == p.threeNumber[(i+1)%3] {
			return errors.New("数値が重複しています")
		}
	}

	return nil
}
