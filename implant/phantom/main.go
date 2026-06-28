package main


import "C"


import (
	"github.com/cryptdefender3232/phantom/implant/phantom/runner"
)

var isRunning bool = false

//export {{.}}
func {{.}} () {
	if !isRunning {
		isRunning = true
		main()
	}
}

func main() {
	runner.Main()
}
