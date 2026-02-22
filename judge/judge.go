package judge

import (
	"fmt"
)

const (
	maxNumber = 3
	winCount  = 3
)

type unit interface {
	Name() string
	Number() [maxNumber]int
	GuessNumber() [maxNumber]int
}

type status struct {
	critical int
	hit      int
	nothing  int
}

func NewJudge() *status {
	return &status{}
}

func (s *status) resetStatus() {
	s.critical = 0
	s.hit = 0
	s.nothing = 0
}

func (s *status) checkWinner(u unit) bool {
	if s.critical == winCount {
		fmt.Printf("%s Win!!!\n", u.Name())
		return true
	}
	return false
}

func (s *status) JudgeNumber(g, n unit) bool {
	guessNumber := g.GuessNumber()
	selectNumber := n.Number()

	s.resetStatus()

	for i := range maxNumber {
		if judgeCriical(guessNumber[i], selectNumber[i]) {
			s.critical++
		} else if judgeHit(guessNumber[i], selectNumber) {
			s.hit++
		} else {
			s.nothing++
		}
	}
	fmt.Printf(" - %s Result -\n", g.Name())
	fmt.Printf("| Cri | Hit | Not |\n")
	fmt.Printf("|  %d  |  %d  |  %d  |\n",
		s.critical,
		s.hit,
		s.nothing,
	)
	fmt.Printf(" -----------------\n")
	fmt.Println()

	return s.checkWinner(g)
}

func judgeCriical(guessNumber int, selectNumber int) bool {
	return guessNumber == selectNumber
}

func judgeHit(guessNumber int, selectNumber [3]int) bool {
	for i := range maxNumber {
		if guessNumber == selectNumber[i] {
			return true
		}
	}

	return false
}
