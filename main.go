package main

import (
	"errors"
	"fmt"
)

func main() {
	// sentence := printMyResult("Saya sedang")
	// fmt.Println(sentence)

	// result := add(10, 20)
	// fmt.Println(result)

	// scores := []int{10, 5, 8, 9, 7}
	// total := sum(scores)
	// fmt.Println(total)

	result, err := calculate(10, 2, "-")
	if err != nil {
		fmt.Println("Terjadi Kesalahan")
		fmt.Println(err.Error())
	} else {
		fmt.Println("Hasil:", result)
	}
}

func calculate(number, numbertwo int, operation string) (int, error) {
	var result int
	var errorResult error

	switch operation {
	case "+":
		result = number + numbertwo
	case "-":
		result = number - numbertwo
	case "*":
		result = number * numbertwo
	case "/":
		if numbertwo == 0 {
			errorResult = errors.New("division by zero")
		} else {
			result = number / numbertwo
		}
	default:
		errorResult = errors.New("unknown operation")
	}
	return result, errorResult
}

// func printMyResult(sentence string) string {
// 	newSentence := sentence + " belajar golang"
// 	return newSentence
// }

func sum(numbers []int) int {
	var total int

	for _, number := range numbers {
		total = total + number
	}
	return total
}
