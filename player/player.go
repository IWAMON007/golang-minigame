package player

import (
	"errors"
	"fmt"
	"strconv"
)

type player struct {
	threeNumber [3]int
}

func NewPlayer() *player {
	return &player{}
}

func (p *player) ShowNumber() {
	fmt.Printf("Player Number : ")

	for i := range 3 {
		fmt.Print(p.threeNumber[i])
	}

	fmt.Println()
}

// ShowNumber()の追加により、戻り値のthreeNumberを省略
func (p *player) SelectNumber() error {
	var input string

	fmt.Println("----Playre----")
	fmt.Printf("Select : ")
	_, err := fmt.Scanf("%s", &input)

	if err != nil {
		return errors.New("入力エラーです。")
	}

	if 3 != len(input) {
		return errors.New("数値は３桁です。")
	}

	for i := range 3 {
		n, err := strconv.Atoi(string(input[i]))

		if err != nil {
			return errors.New("整数値を入力してください。")
		}

		p.threeNumber[i] = n
	}

	if err = p.checkDuplicateNumbers(); err != nil {
		return err
	}

	return nil
}

func (p *player) checkDuplicateNumbers() error {
	for i := range 3 {
		if p.threeNumber[i%3] == p.threeNumber[(i+1)%3] {
			return errors.New("数値が重複しています")
		}
	}

	return nil
}
