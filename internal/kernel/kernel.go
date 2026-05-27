package kernel

import (
	"fmt"
	"io"
	"os"
)

type Kernel struct {
	nextPID   PID
	processes []*Process
	stdout    io.Writer
}

func New() *Kernel {
	kernel := &Kernel {
		nextPID: 1,
		stdout: os.Stdout,
	}
	return kernel 
}

func NewWithOutput(stdout io.Writer) *Kernel {
	kernel := New()
	kernel.stdout = stdout
	return kernel 
}

// Spawn creates a new process with the given name and program and returns its PID.
func (k *Kernel) Spawn(name string, program Program) PID {
	// 1. allocate the next PID
	pid := k.nextPID
	// 2. increment nextPID
	k.nextPID ++
	// 3. create a Runnable Process
	process := &Process {
		PID: pid,
		Name: name,
		program: program,
		State: Runnable,
	}
	// 4. append it to k.processes
	k.processes = append(k.processes, process)
	// 5. return the PID
	return pid 
}

func (k *Kernel) Run() {
	// 1. print "kernel: boot"
	fmt.Fprintln(k.stdout, "kernel: boot")
	// 2. repeatedly find the next Runnable process
	for {
		process := k.nextRunnableProcess()
		// 3. halt when no Runnable process exists
		if process == nil {
			fmt.Fprintln(k.stdout, "kernel: halt")
			return
		}
		// 4. run each selected process
		k.runProcess(process)
	}
}

func (k *Kernel) nextRunnableProcess() *Process {
	// return the first process whose State is Runnable.
	for _, process := range k.processes {
		if process.State == Runnable {
			return process
		}
	}
	return nil
}

func (k *Kernel) runProcess(process *Process) {
	// 1. set process.State to Running
	process.State = Running
	// 2. print the scheduler running line
	fmt.Fprintf(k.stdout, "sched: pid=%d name=%s state=running\n", process.PID, process.Name)

	// 3. create a Context with k and process
	ctx := &Context {
		kernel: k,
		process: process,
	}
	// 4. call process.program(ctx)
	process.program(ctx)
	// 5. set process.State to Exited
	process.State = Exited
	// 6. print the scheduler exited line
	fmt.Fprintf(k.stdout, "sched: pid=%d name=%s state=exited\n", process.PID, process.Name)
}

func (k *Kernel) sysWrite(process *Process, fd int, message string) {
	// print the sys_write line.
	fmt.Fprintf(k.stdout, "sys_write: pid=%d fd=%d %s\n", process.PID, fd, message)
}
