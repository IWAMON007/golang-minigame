package show

import (
	"fmt"
)

const (
	maxNumber = 3
)

// unitは、Name()とNumber()を持つ型を表すインターフェース
// これらのメソッドを実装していれば、どんな型でもunitとして扱える
type unit interface {
	Name() string
	Number() [maxNumber]int
}

func ShowNumber(u unit) {
	fmt.Printf("%s: ", u.Name())

	for _, n := range u.Number() {
		fmt.Print(n)
	}

	fmt.Println()
}
