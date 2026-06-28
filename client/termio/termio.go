package termio

import "os"

var (
	interactiveInput  = os.Stdin
	interactiveOutput = os.Stdout
)

func InteractiveInput() *os.File {
	return interactiveInput
}

func InteractiveOutput() *os.File {
	return interactiveOutput
}
