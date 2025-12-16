package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Welcome to calculator")
	fmt.Println("Type: add|sub|mul|div a b")
	fmt.Println("Type 'help' or 'exit'")

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("> ")
		scanner.Scan()
		input := scanner.Text()

		if input == "exit" {
			fmt.Println("bye ra puka")
			break
		}
		if input == "help" {
			fmt.Println("Usage: add|sub|mul|div a b")
			continue
		}

		parts := strings.Fields(input)
		if len(parts) != 3 {
			fmt.Println("invalid input exmaple:add 10 5")
			continue
		}

		operation := parts[0]
		num1, err1 := strconv.Atoi(parts[1])
		num2, err2 := strconv.Atoi(parts[2])

		if err1 != nil || err2 != nil {
			fmt.Println("some kind of error while converting int o numerics", err1, err2)
			continue
		}

		ans, err := calci(operation, num1, num2)
		if err != nil {
			fmt.Println("some shit happend in the fuc", err)
		}
		fmt.Println("answer:", ans)
	}

}

func calci(op string, a, b int) (int, error) {
	switch op {
	case "add":
		return a + b, nil
	case "sub":
		return a - b, nil
	case "mul":
		return a * b, nil
	case "div":
		if b == 0 {
			return 0, fmt.Errorf("division by zero")
		}
		return a / b, nil
	default:
		return 0, fmt.Errorf("unknown operation: %s", op)
	}
}
