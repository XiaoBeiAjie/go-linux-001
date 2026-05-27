package kernel

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewInitializesKernel(t *testing.T) {
	k := New()
	if k == nil {
		t.Fatal("New returned nil")
	}
	if k.nextPID != 1 {
		t.Fatalf("expected nextPID to start at 1, got %d", k.nextPID)
	}
	if k.stdout == nil {
		t.Fatal("expected stdout to be initialized")
	}
}

func TestSpawnCreatesRunnableProcess(t *testing.T) {
	var output bytes.Buffer
	k := NewWithOutput(&output)

	pid := k.Spawn("init", func(ctx *Context) {})

	if pid != 1 {
		t.Fatalf("expected first pid to be 1, got %d", pid)
	}
	if k.nextPID != 2 {
		t.Fatalf("expected nextPID to become 2, got %d", k.nextPID)
	}
	if len(k.processes) != 1 {
		t.Fatalf("expected one process, got %d", len(k.processes))
	}

	process := k.processes[0]
	if process.PID != 1 {
		t.Fatalf("expected process PID 1, got %d", process.PID)
	}
	if process.Name != "init" {
		t.Fatalf("expected process name init, got %q", process.Name)
	}
	if process.State != Runnable {
		t.Fatalf("expected process state runnable, got %s", process.State)
	}
	if process.program == nil {
		t.Fatal("expected process program to be set")
	}
}

func TestKernelRunsInitProcess(t *testing.T) {
	var output bytes.Buffer
	k := NewWithOutput(&output)

	var pid PID
	pid = k.Spawn("init", func(ctx *Context) {
		if ctx.PID() != pid {
			t.Fatalf("expected pid %d, got %d", pid, ctx.PID())
		}

		ctx.SysWrite(1, "hello")
	})

	k.Run()

	got := output.String()
	wantLines := []string{
		"kernel: boot",
		"sched: pid=1 name=init state=running",
		"sys_write: pid=1 fd=1 hello",
		"sched: pid=1 name=init state=exited",
		"kernel: halt",
	}

	for _, line := range wantLines {
		if !strings.Contains(got, line) {
			t.Fatalf("expected output to contain %q, got:\n%s", line, got)
		}
	}
}

func TestForkWaitReapsZombieChild(t *testing.T) {
	var output bytes.Buffer
	k := NewWithOutput(&output)

	k.Spawn("init", func(ctx *Context) {
		childPID := ctx.Fork("worker", func(child *Context) {
			if child.ParentPID() != ctx.PID() {
				t.Fatalf("expected parent pid %d, got %d", ctx.PID(), child.ParentPID())
			}

			child.SysWrite(1, "child work")
			child.Exit(7)
		})

		code, ok := ctx.Wait(childPID)
		if !ok {
			t.Fatalf("expected wait for child %d to succeed", childPID)
		}
		if code != 7 {
			t.Fatalf("expected child exit code 7, got %d", code)
		}

		ctx.SysWrite(1, "parent observed child exit")
	})

	k.Run()

	got := output.String()
	wantLines := []string{
		"fork: parent=1 child=2 name=worker",
		"wait: parent=1 child=2 state=blocked",
		"sched: pid=2 name=worker state=running",
		"sys_write: pid=2 fd=1 child work",
		"sched: pid=2 name=worker state=zombie exit=7",
		"wait: parent=1 child=2 exit=7",
		"sys_write: pid=1 fd=1 parent observed child exit",
	}

	for _, line := range wantLines {
		if !strings.Contains(got, line) {
			t.Fatalf("expected output to contain %q, got:\n%s", line, got)
		}
	}
}

func TestExitStopsCurrentProgram(t *testing.T) {
	var output bytes.Buffer
	k := NewWithOutput(&output)

	k.Spawn("init", func(ctx *Context) {
		ctx.Exit(5)
		ctx.SysWrite(1, "should not run")
	})

	k.Run()

	got := output.String()
	if !strings.Contains(got, "sched: pid=1 name=init state=exited exit=5") {
		t.Fatalf("expected init to exit with code 5, got:\n%s", got)
	}
	if strings.Contains(got, "should not run") {
		t.Fatalf("expected Exit to stop program, got:\n%s", got)
	}
}

