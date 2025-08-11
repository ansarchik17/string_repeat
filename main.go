package main

import "fmt"

func main() {
	result := RepeatStr(5, "Ansar")
	fmt.Println(result)
}
func RepeatStr(repetitions int, value string) string {
	total := ""
	for i := 0; i < repetitions; i++ {
		total += value
	}
	return total
}
