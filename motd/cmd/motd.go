package main

import (
	"fmt"

	"github.com/kaaax0815/0nd/motd/pkg/parts"
)

func main() {
	header := parts.NewHeaderPart()
	fmt.Println(header)
	fmt.Println()

	restart := parts.NewRestartPart()
	if restart != "" {
		fmt.Println(restart)
		fmt.Println()
	}

	kernel := parts.NewKernelPart()
	if kernel != "" {
		fmt.Println(kernel)
		fmt.Println()
	}
}
