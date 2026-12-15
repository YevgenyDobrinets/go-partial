package main

import (
	"fmt"
	"os"
)

func main() {
	host, err := os.Hostname()
	if err != nil {
		host = "unknown"
	}
	fmt.Println("a-healthy OK on", host)
}
