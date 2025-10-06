package main

import (
	"Math/rand"
	"errors"
	"fmt"
	"time"
)

// finding the complement of an angle and finding the suplement of an angle

func findComplement(s []int) error {

	for j := 0; j < len(s); j++ {

		if s[j] > 90 {

			return errors.New("this number is bigger than 90")

		} else {

			comple := 90 - s[j]

			fmt.Println("number:", s[j], "complement:", comple)
			fmt.Println("")
		}
	}
	return nil
}

func findSuplement(s []int) {

	for k := 0; k < len(s); k++ {

		suple := 180 - s[k]

		fmt.Println("number", s[k], "suplement", suple)
		fmt.Println("")

	}

}

func main() {

	rand.Seed(time.Now().UnixNano())

	s := []int{}

	for i := 0; i < 10; i++ {

		r := rand.Intn(180)

		s = append(s, r)

		fmt.Println("Number:", s)

	}

	findSuplement(s)

	err := findComplement(s)

	if err != nil {

		fmt.Println("Error:", err)
	}

}
