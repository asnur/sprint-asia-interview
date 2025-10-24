package main

import (
	"fmt"
)

func gradingStudents(grades []int) []int {
	for i, grade := range grades {
		if grade >= 38 {
			nextMultiple := ((grade / 5) + 1) * 5 // eg: 73 : 5 = 14 (rounded down because using int not float) + 1 = 15 * 5 = 75
			if nextMultiple-grade < 3 {
				grades[i] = nextMultiple
			}
		}
	}
	return grades
}

func main() {
	input := []int{73, 67, 38, 33}

	result := gradingStudents(input)
	for _, r := range result {
		fmt.Println(r)
	}
}
