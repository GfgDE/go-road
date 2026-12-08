package main

import (
	"fmt"
)

func main() {

	var n int

	fmt.Print("Введите количество чисел: ")

	_, err := fmt.Scan(&n)
	if err != nil {
		fmt.Println("Ошибка ввода количества чисел:", err)
		return
	}

	if n <= 0 {
		fmt.Println("Количество чисел должно быть больше 0")
		return
	}

	var min, max int64
	var sum int64
	var evenCount, oddCount int

	var num int64

	_, err = fmt.Scan(&num)
	if err != nil {
		fmt.Println("Ошибка ввода числа:", err)
		return
	}

	min = num
	max = num
	sum = num

	if num%2 == 0 {
		evenCount++
	} else {
		oddCount++
	}

	for i := 1; i < n; i++ {
		_, err := fmt.Scan(&num)
		if err != nil {
			fmt.Println("Ошибка ввода числа:", err)
			return
		}

		if num < min {
			min = num
		}

		if num > max {
			max = num
		}

		sum += num

		if num%2 == 0 {
			evenCount++
		} else {
			oddCount++
		}
	}

	fmt.Println("\nРезультаты статистики:")
	fmt.Println("min:", min)
	fmt.Println("max:", max)
	fmt.Println("sum:", sum)
	fmt.Println("Чётных чисел:", evenCount)
	fmt.Println("Нечётных чисел:", oddCount)

	var statusCode int

	fmt.Print("\nВведите HTTP-код ответа: ")

	_, err = fmt.Scan(&statusCode)
	if err != nil {
		fmt.Println("Ошибка ввода HTTP-кода:", err)
		return
	}

	fmt.Print("Классификация HTTP-кода: ")

	switch {
	case statusCode < 100 || statusCode > 599:
		fmt.Println("Невалидный HTTP-код")
	case statusCode >= 100 && statusCode <= 199:
		fmt.Println("1xx — информационный ответ")
	case statusCode >= 200 && statusCode <= 299:
		fmt.Println("2xx — успешный ответ")
	case statusCode >= 300 && statusCode <= 399:
		fmt.Println("3xx — перенаправление")
	case statusCode >= 400 && statusCode <= 499:
		fmt.Println("4xx — ошибка клиента")
	case statusCode >= 500 && statusCode <= 599:
		fmt.Println("5xx — ошибка сервера")
	}
}
