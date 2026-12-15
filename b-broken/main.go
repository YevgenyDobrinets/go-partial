package main

import "fmt"

func main() {
	fmt.Println("b-broken")
	// Намеренная синтаксическая ошибка ниже — незакрытая скобка и лишний токен.
	if true {
		fmt.Println("never closed"
}
