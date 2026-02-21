package player

import (
	"errors"
	"fmt"
	"strconv"
)

const (
	maxNumber = 3
)

type player struct {
	name        string
	threeNumber [maxNumber]int
}

func NewPlayer() *player {
	return &player{name: "Player"}
}

// getter Go言語の場合先頭にGetはつけない
func (p *player) Name() string {
	return p.name
}

// getter Go言語の場合先頭にGetはつけない
func (p *player) Number() [maxNumber]int {
	return p.threeNumber
}

func (p *player) SelectNumber() error {
	var input string

	fmt.Println("----Playre----")
	fmt.Printf("Select : ")
	_, err := fmt.Scanf("%s", &input)

	if err != nil {
		return errors.New("入力エラーです。")
	}

	if maxNumber != len(input) {
		return errors.New("数値は３桁です。")
	}

	for i := range maxNumber {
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
	for i := range maxNumber {
		if p.threeNumber[i%3] == p.threeNumber[(i+1)%3] {
			return errors.New("数値が重複しています")
		}
	}

	return nil
}
