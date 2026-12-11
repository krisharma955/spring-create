package main

import (
	"os"

	"github.com/krisharma955/spring-create/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
