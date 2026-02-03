package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	var a, b float64
	var op string

	fmt.Print("Enter first number: ")
	_, err := fmt.Fscan(reader, &a)
	if err != nil {
		fmt.Println("Invalid first number:", err)
		return
	}

	fmt.Print("Enter operator (+ - * /): ")
	_, err = fmt.Fscan(reader, &op)
	if err != nil {
		fmt.Println("Invalid operator:", err)
		return
	}

	fmt.Print("Enter second number: ")
	_, err = fmt.Fscan(reader, &b)
	if err != nil {
		fmt.Println("Invalid second number:", err)
		return
	}

	var result float64
	switch op {
	case "+":
		result = a + b
	case "-":
		result = a - b
	case "*":
		result = a * b
	case "/":
		if b == 0 {
			fmt.Println("Error: division by zero")
			return
		}
		result = a / b
	default:
		fmt.Println("Unsupported operator:", op)
		return
	}

	fmt.Printf("Result: %v\n", result)
}
