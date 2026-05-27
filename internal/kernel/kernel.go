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

type ProcessExit struct {}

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
	return k.spwamProcess(0, name, program)
}

func (k *Kernel) spwamProcess(parentPID PID, name string, program Program) PID {
	// 1. allocate the next PID
	pid := k.nextPID
	// 2. increment nextPID
	k.nextPID ++
	// 3. create a Runnable Process
	process := &Process {
		PID: pid,
		ParentPID: parentPID,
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
	
	
	exitBySyscall := false
	func() {
		defer func() {
			recoverd := recover()
			if recoverd == nil {
				return 
			}
			if _, ok := recoverd.(ProcessExit); ok {
				exitBySyscall = true
				return 
			}
			panic(recoverd)
		}()
		// 4. call process.program(ctx)
		process.program(ctx)
	} ()

	if !exitBySyscall && process.State == Running {
		// normal exit with exitCode = 0
		k.exitProcess(process, 0)
	}
}

func (k *Kernel) sysWrite(process *Process, fd int, message string) {
	// print the sys_write line.
	fmt.Fprintf(k.stdout, "sys_write: pid=%d fd=%d %s\n", process.PID, fd, message)
}

func (k *Kernel) fork (parent *Process, name string, program Program) PID {
	// fork a new process
	pid := k.spwamProcess(parent.PID, name, program)
	fmt.Fprintf(k.stdout, "fork: parent=%d child=%d name=%s\n", parent.PID, pid, name)
	return pid
}

func (k *Kernel) exitProcess(process *Process, exitCode int) {
	// set process exitCode
	process.ExitCode = exitCode

	if process.ParentPID == 0 {
		// root process exit with State = Exited
		process.State = Exited
		fmt.Fprintf(k.stdout, "sched: pid=%d name=%s state=exited exit=%d\n", process.PID, process.Name, exitCode)
		return 
	}

	// non-root process exit with State = Zombie 
	process.State = Zombie 
	fmt.Fprintf(k.stdout, "sched: pid=%d name=%s state=zombie exit=%d\n", process.PID, process.Name, exitCode)
	
}

func (k *Kernel) wait(parent *Process, childPID PID) (int, bool){
	// find childProcess
	child := k.findProcess(childPID)
	if child == nil {
		fmt.Fprintf(k.stdout, "wait: parent=%d child=%d error=no-child\n", parent.PID, childPID)
		return 0, false
	}

	// if child is Runnable, wait for it to run 
	if child.State == Runnable {
		fmt.Fprintf(k.stdout, "wait: parent=%d child=%d state=blocked\n", parent.PID, childPID)
		k.runProcess(child)
	}

	// if child is not Zombie, return error
	if child.State != Zombie {
		fmt.Fprintf(k.stdout, "wait: parent=%d child=%d error=not-zombie\n", parent.PID, childPID)
		return 0, false	
	}

	// if child is Zombie, return exitCode and true
	child.State = Exited
	fmt.Fprintf(k.stdout, "wait: parent=%d child=%d exit=%d\n", parent.PID, childPID, child.ExitCode)
	return child.ExitCode, true
}

func (k *Kernel) findProcess(pid PID) *Process {
	for _, p := range k.processes {
		if p.PID == pid {
			return p
		}
	}
	return nil
}