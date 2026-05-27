package kernel

type PID int

type ProcessState string

const (
	Runnable ProcessState = "runnable"
	Running  ProcessState = "running"
	Zombie   ProcessState = "zombie"
	Exited   ProcessState = "exited"
)

type Program func(ctx *Context)

type Process struct {
	PID   PID
	ParentPID PID
	Name  string
	State ProcessState
	ExitCode int

	program Program
}
