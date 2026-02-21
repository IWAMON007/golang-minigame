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
	guessNumber [maxNumber]int
}

func NewPlayer() *player {
	return &player{name: "Player"}
}

func (p *player) Name() string {
	return p.name
}

func (p *player) Number() [maxNumber]int {
	return p.threeNumber
}

func (p *player) GuessNumber() [maxNumber]int {
	return p.guessNumber
}

func (p *player) SelectThreeNumber() error {
	fmt.Println("----- Plaer -----")
	fmt.Printf("Select Your Number : ")
	return SetThreeNumber(&p.threeNumber)
}

func (p *player) SelectGuessNumber() error {
	fmt.Println("----- Plaer -----")
	fmt.Printf("Guess CPU Number : ")
	return SetThreeNumber(&p.guessNumber)
}

func SetThreeNumber(number *[maxNumber]int) error {
	n, err := inputNumber()

	if err != nil {
		return err
	}

	*number = n

	return checkDuplicateNumbers(number)
}

func inputNumber() ([3]int, error) {
	var input string
	var number [maxNumber]int

	_, err := fmt.Scanf("%s", &input)

	if err != nil {
		return number, errors.New("入力エラーです。")
	}

	if maxNumber != len(input) {
		return number, errors.New("数値は３桁です。")
	}

	for i := range maxNumber {
		n, err := strconv.Atoi(string(input[i]))

		if err != nil {
			return number, errors.New("整数値を入力してください。")
		}

		number[i] = n
	}

	return number, nil
}

func checkDuplicateNumbers(number *[maxNumber]int) error {
	for i := range maxNumber {
		if number[i%3] == number[(i+1)%3] {
			return errors.New("数値が重複しています")
		}
	}

	return nil
}
