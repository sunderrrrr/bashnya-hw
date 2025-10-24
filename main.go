package main

import "fmt"

func main() {
	var n int
	_, err := fmt.Scan(&n)
	if err != nil {
		fmt.Printf("input err: %v\n", err)
	}
	if n >= 12307 {
		fmt.Printf("Введенное число %d больше или равно 12307\n", n)
	}
	for n < 12307 {
		if n < 0 {
			n += -1
		} else if n%7 == 0 {
			n *= 39
		} else if n%9 == 0 {
			n *= 13
			n++
			continue
		} else {
			n += 2
			n *= 3
		}

		if n%13 == 0 && n%9 == 0 {
			fmt.Printf("service err: %d multiple of 13 and 7\n", n)
			return
		} else {
			n++
		}
	}
	fmt.Printf("Финальный результат: %d\n", n)
}
