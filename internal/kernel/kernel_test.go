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
