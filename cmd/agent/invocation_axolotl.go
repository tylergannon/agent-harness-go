//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package main

import (
	"os"

	axi "github.com/tylergannon/axolotl"
)

func runInvocation(run func() int) int {
	return axi.RunStatus(os.Args, run)
}
