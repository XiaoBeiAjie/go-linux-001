package kernel

type Context struct {
	kernel  *Kernel
	process *Process
}

func (ctx *Context) PID() PID {
	// return current process PID.
	return ctx.process.PID 
}

func (ctx *Context) SysWrite(fd int, message string) {
	// call back into kernel.sysWrite with the current process.
	ctx.kernel.sysWrite(ctx.process, fd, message)
}
