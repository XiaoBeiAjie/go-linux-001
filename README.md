# go-linux-001-lab-practice

这是 `go-linux-001-lab` 的练习版。

目标不是照抄老项目，而是自己实现一个逐步扩展的 toy kernel：

- 创建 `Kernel`
- 创建 `Process`
- 管理进程状态
- 用调度器运行 `Runnable` 进程
- 通过 `Context` 暴露受控 syscall
- 让 `SysWrite` 通过 kernel 输出
- 模拟进程生命周期：`Fork`、`Exit`、`Wait`、zombie 回收

## 怎么练

先运行测试：

```bash
go test ./...
```

第一次测试可能失败。按失败信息、代码里的 `TODO` 和文档路线逐步实现。

## Step 1: Kernel Boot + Scheduler

目标：跑通一个最小内核，能创建 `init` 进程并执行 `SysWrite`。

建议顺序：

1. 实现 `New` 和 `NewWithOutput`
2. 实现 `Spawn`
3. 实现 `Run`
4. 实现 `nextRunnableProcess`
5. 实现 `runProcess`
6. 实现 `Context.PID`
7. 实现 `Context.SysWrite`

详细说明见 [docs/implementation-guide.md](docs/implementation-guide.md)。

## Step 2: Process Lifecycle

目标：理解父子进程、退出码、等待和 zombie 回收。

建议顺序：

1. 给 `ProcessState` 增加 `Zombie`
2. 给 `Process` 增加 `ParentPID` 和 `ExitCode`
3. 把 `Spawn` 底层抽出成 `spawnProcess(parentPID, name, program)`
4. 实现 `Context.ParentPID`
5. 实现 `Context.Fork`
6. 实现 `Context.Exit`
7. 实现 `Context.Wait`
8. 补测试覆盖 fork、exit、wait、zombie 回收

详细路线见 [docs/step-2-process-lifecycle.md](docs/step-2-process-lifecycle.md)。

每完成一步都运行：

```bash
go test ./...
```

## 约定

这个项目由你自己实现。我会负责：

- 维护老项目 `go-linux-001-lab`
- 看你的实现并指出问题
- 在你卡住时只给提示，尽量不直接替你写答案

如果你想要我检查你的代码，可以直接说：“帮我 review 练习项目”。
