package greetings

import "fmt"

// Hello returns a friendly greeting for the given name.
func Hello(name string) string {
	if name == "" {
		name = "world"
	}
	return fmt.Sprintf("Hello, %s!", name)
}
