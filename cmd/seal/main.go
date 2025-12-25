package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: seal <command> [arguments]")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "encrypt":
		fmt.Println("encrypt: not implemented")
	case "decrypt":
		fmt.Println("decrypt: not implemented")
	case "info":
		fmt.Println("info: not implemented")
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", os.Args[1])
		os.Exit(1)
	}
}
