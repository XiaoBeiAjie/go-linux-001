# Step 2: Process Lifecycle

这一步练的是进程生命周期，不练真实操作系统里的完整 `fork()`。

Go 不能复制当前函数调用栈，所以本项目里的 `Fork` 是教学版：

```go
childPID := ctx.Fork("worker", func(child *Context) {
    child.SysWrite(1, "child work")
    child.Exit(7)
})
```

它保留四个核心概念：

- 父进程创建子进程
- 子进程有自己的 PID，并记录父进程 PID
- 子进程退出时记录 exit code
- 父进程 `Wait` 后回收 zombie 子进程

## 最终运行故事

你要实现出这条链路：

```text
init starts
-> init calls Fork
-> kernel creates child process with ParentPID=init.PID
-> init calls Wait(childPID)
-> kernel runs child while parent is waiting
-> child calls Exit(7)
-> child becomes Zombie
-> Wait observes child zombie
-> Wait returns exit code 7
-> child becomes Exited
-> init continues
-> init returns and exits with code 0
```

## 任务 1: 扩展进程状态

在 `ProcessState` 里增加：

```go
Zombie ProcessState = "zombie"
```

先理解状态含义：

- `Runnable`: 可以被调度
- `Running`: 正在运行
- `Zombie`: 已经退出，但父进程还没 `Wait`
- `Exited`: 已经完成生命周期，不能再被调度

验收点：

- `nextRunnableProcess` 仍然只返回 `Runnable`
- `Zombie` 进程不能被普通调度器再次运行

## 任务 2: 扩展 Process

给 `Process` 增加两个字段：

```go
ParentPID PID
ExitCode  int
```

含义：

- `ParentPID == 0` 表示 root process，比如 `init`
- 子进程的 `ParentPID` 应该等于创建它的进程 PID
- `ExitCode` 在进程退出时写入

验收点：

- `Spawn("init", ...)` 创建的进程 `ParentPID` 是 `0`
- `Fork` 创建的进程 `ParentPID` 是父进程 PID

## 任务 3: 抽出 spawnProcess

不要让 `Spawn` 和 `Fork` 各写一遍创建进程逻辑。

建议结构：

```go
func (k *Kernel) Spawn(name string, program Program) PID {
    return k.spawnProcess(0, name, program)
}

func (k *Kernel) spawnProcess(parentPID PID, name string, program Program) PID {
    // 分配 PID
    // 创建 Process
    // append 到进程表
    // 返回 PID
}
```

验收点：

- 原来的 Step 1 测试仍然通过
- 第一个进程 PID 仍然是 `1`
- 第二个进程 PID 应该是 `2`

## 任务 4: 实现 ParentPID

在 `Context` 上加：

```go
func (ctx *Context) ParentPID() PID
```

它只应该读取当前进程的 `ParentPID`。

验收点：

- 子进程里调用 `child.ParentPID()` 能拿到父进程 PID

## 任务 5: 实现 Fork

在 `Context` 上加：

```go
func (ctx *Context) Fork(name string, program Program) PID
```

它应该调用 kernel 内部方法：

```go
func (k *Kernel) fork(parent *Process, name string, program Program) PID
```

思考边界：

- `Context` 是用户程序能看到的入口
- `Kernel` 才真正修改进程表
- `Process` 不应该自己把自己 append 到 kernel

建议输出：

```text
fork: parent=1 child=2 name=worker
```

验收点：

- `Fork` 返回 child PID
- 进程表里多了一个 `Runnable` 子进程
- 子进程 `ParentPID` 正确

## 任务 6: 实现 Exit

在 `Context` 上加：

```go
func (ctx *Context) Exit(code int)
```

这里有一个关键问题：`Exit` 之后，当前 program 不应该继续执行。

你可以先用最直接的方式理解它：

```text
ctx.Exit(7)
ctx.SysWrite(1, "should not run")
```

第二行不应该执行。

参考实现会用一个特殊 panic 作为控制流信号：

```go
type processExit struct{}
```

然后在 `runProcess` 里只 recover 这个特殊信号，其他 panic 继续抛出。

验收点：

- `Exit(7)` 会设置 `ExitCode=7`
- 子进程退出后变成 `Zombie`
- root process 退出后可以直接变成 `Exited`
- `Exit` 后面的用户程序代码不会继续执行

## 任务 7: 理解匿名函数和 recover

你会看到这种结构：

```go
func() {
    defer func() {
        recovered := recover()
        // handle processExit
    }()

    process.program(ctx)
}()
```

这不是 goroutine。没有 `go` 关键字，所以它只是同步执行的匿名函数。

这里包一层是为了把 `recover` 限制在 `process.program(ctx)` 这段调用里。这样 program 因为 `Exit` 提前结束后，外层 `runProcess` 还能继续做收尾判断。

验收点：

- 正常 return 的进程默认 exit code 是 `0`
- 调用 `Exit(code)` 的进程使用指定 exit code
- 普通 bug panic 不应该被静默吞掉

## 任务 8: 实现 Wait

在 `Context` 上加：

```go
func (ctx *Context) Wait(childPID PID) (int, bool)
```

建议语义：

- 如果 `childPID` 不存在，返回 `(0, false)`
- 如果它不是当前进程的子进程，返回 `(0, false)`
- 如果子进程还是 `Runnable`，父进程等待时先运行这个子进程
- 如果子进程变成 `Zombie`，读取 `ExitCode`
- 回收子进程：把它从 `Zombie` 变成 `Exited`
- 返回 `(exitCode, true)`

建议输出：

```text
wait: parent=1 child=2 state=blocked
wait: parent=1 child=2 exit=7
```

验收点：

- 父进程能拿到子进程 exit code
- `Wait` 后子进程不再是 `Zombie`
- 父进程 `Wait` 后还能继续执行自己的后续代码

## 建议测试顺序

先不要一口气写完整测试。按下面顺序加，每次只让一个测试失败。

### 1. Fork 创建子进程

测试点：

- `Fork` 返回 PID `2`
- 子进程在进程表中存在
- 子进程状态是 `Runnable`
- 子进程 `ParentPID` 是 `1`

### 2. 子进程能看到 ParentPID

测试点：

- 在子进程 program 里断言 `child.ParentPID() == parentPID`

### 3. Exit 记录退出码

测试点：

- 子进程调用 `Exit(7)`
- 输出里出现 `state=zombie exit=7`

### 4. Exit 停止后续代码

测试点：

```go
ctx.Exit(5)
ctx.SysWrite(1, "should not run")
```

输出里不应该出现 `should not run`。

### 5. Wait 回收 zombie

测试点：

- 父进程 `Wait(childPID)` 返回 `(7, true)`
- 输出里出现 `wait: parent=1 child=2 exit=7`

## 常见错误

- `Fork` 里忘了设置 `ParentPID`
- `Exit` 只是设置状态，但没有阻止后面的 program 继续跑
- 子进程退出后直接变 `Exited`，导致父进程没有机会 `Wait`
- `Wait` 不检查父子关系，导致一个进程能回收别人的子进程
- `recover` 吞掉了所有 panic，真实 bug 被隐藏
- `nextRunnableProcess` 把 `Zombie` 也当成可运行进程

## 完成本章后你应该能解释

- 为什么 zombie 不是“还在运行”的进程
- 为什么父进程要 `Wait`
- 为什么 `Exit` 需要停止当前 program 后续代码
- 为什么 `Context` 负责暴露 syscall，真正修改状态的是 `Kernel`
- 为什么这里的 `Fork` 只是教学版，不是真 Unix `fork()`
