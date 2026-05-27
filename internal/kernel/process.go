package kernel

type PID int

type ProcessState string

const (
	Runnable ProcessState = "runnable"
	Running  ProcessState = "running"
	Exited   ProcessState = "exited"
)

type Program func(ctx *Context)

type Process struct {
	PID   PID
	Name  string
	State ProcessState

	program Program
}
