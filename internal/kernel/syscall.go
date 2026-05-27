package kernel

type Context struct {
	kernel  *Kernel
	process *Process
}

func (ctx *Context) PID() PID {
	// return current process PID.
	return ctx.process.PID 
}

func (ctx *Context) ParentPID() PID {
	return ctx.process.ParentPID
}

func (ctx *Context) SysWrite(fd int, message string) {
	// call back into kernel.sysWrite with the current process.
	ctx.kernel.sysWrite(ctx.process, fd, message)
}

func (ctx *Context) Fork(name string, program Program) PID {
	return ctx.kernel.fork(ctx.process, name, program)
} 

func (ctx *Context) Exit(code int) {
	ctx.kernel.exitProcess(ctx.process, code)
	panic(ProcessExit{})
}

func (ctx *Context) Wait(childPID PID) (int, bool) {
	return ctx.kernel.wait(ctx.process, childPID)
}