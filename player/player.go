package player

import (
	"errors"
	"fmt"
	"strconv"
)

type player struct {
	threeNumber [3]int
}

func (p player) selectNumber() ([3]int, error) {
	var input string

	fmt.Println("----Playre----")
	fmt.Printf("Select : ")
	_, err := fmt.Scanf("%s", &input)

	if err != nil {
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

	if err = p.checkDuplicateNumbers(&p.threeNumber); err != nil {
		return p.threeNumber, err
	}

	return p.threeNumber, nil
}

func (p player) checkDuplicateNumbers(num *[3]int) error {
	for i := range 3 {
		if num[i%3] == num[(i+1)%3] {
			return errors.New("数値が重複しています")
		}
	}

	return nil
}
