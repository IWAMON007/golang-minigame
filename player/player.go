package player

import (
	"errors"
	"fmt"
	"strconv"
)

type player struct {
	threeNumber [3]int
}

func selectNumber() ([3]int, error) {
	var input string
	var number [3]int

	fmt.Println("----Playre----")
	fmt.Printf("Select : ")
	_, err := fmt.Scanf("%s", &input)

	if err != nil {
		return number, errors.New("入力エラーです。")
	}

	if 3 != len(input) {
		return number, errors.New("数値は３桁です。")
	}

	for i := range 3 {
		n, err := strconv.Atoi(string(input[i]))

		if err != nil {
			return number, errors.New("整数値を入力してください。")
		}

		number[i] = n
	}

	if err = checkDuplicateNumbers(&number); err != nil {
		return number, err
	}

	return number, nil
}
