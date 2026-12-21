package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Pemakaian: go run . path/to/input.cpp")
		os.Exit(1)
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("Gagal membaca file:", err)
		os.Exit(1)
	}

	words := Split(string(data))
	tokens, ok := MultiDFA(words)
	if !ok {
		fmt.Println("Syntax Error")
		return
	}

	names := make([]string, len(tokens))
	for i, t := range tokens {
		names[i] = string(t)
	}
	fmt.Println("[" + strings.Join(names, ", ") + "]")
}
