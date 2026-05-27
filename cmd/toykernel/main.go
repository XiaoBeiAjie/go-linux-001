package main

import "go-linux-001-lab-practice/internal/kernel"

func main() {
	k := kernel.New()

	k.Spawn("init", func(ctx *kernel.Context) {
		ctx.SysWrite(1, "init: hello from user space")
		ctx.SysWrite(1, "init: asking kernel to print through a syscall")
	})

	k.Run()
}
