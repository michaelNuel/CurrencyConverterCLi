package main

import (
	"fmt"
	"os"

	"github.com/michaelNuel/currencyconverter/internal/command"
)

func main() {
	apiKey := os.Getenv("CURRENCY_API_KEY")
	if apiKey == "" {
		fmt.Println("CURRENCY_API_KEY environment variable is not set")
		os.Exit(1)
	}
	command.Execute(apiKey)
}
 