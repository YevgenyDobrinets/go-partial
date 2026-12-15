package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("c-healthy OK at", time.Now().UTC().Format(time.RFC3339))
}
