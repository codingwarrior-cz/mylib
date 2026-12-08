package mylib

import "fmt"

func Greet(name string) string {
	return fmt.Sprintf("Hello %v.\n", name)
}
