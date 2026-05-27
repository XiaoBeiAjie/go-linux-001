package main

import (
	"fmt"
	"go-linux-001-lab-practice/internal/kernel"
)


func main() {
	k := kernel.New()

	k.Spawn("init", func(ctx *kernel.Context) {
		ctx.SysWrite(1, "init: hello from user space")
		childPID := ctx.Fork("worker", func(child *kernel.Context) {
			child.SysWrite(1, "worker: running as child process")
			child.Exit(7)
		})

		code, ok := ctx.Wait(childPID)
		if ok {
			ctx.SysWrite(1, fmt.Sprintf("init: child %d exited with %d", childPID, code))
		}
	})

	k.Run()
}
