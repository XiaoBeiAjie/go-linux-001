# go-linux-001-lab-practice

这是 [`go-linux-001-lab`](../go-linux-001-lab) 的练习版。

这个仓库不是参考答案仓库。它的目标是让你在测试和文档引导下，自己实现一个逐步扩展的 toy kernel。

老项目由我维护，作为可运行参考；这个练习项目由你实现，用来训练从需求拆类型、拆状态、拆控制流的能力。

## 学习目标

当前路线聚焦 Unix/Linux 内核里的几个核心抽象：

- 创建 `Kernel`
- 创建 `Process`
- 管理进程状态
- 用调度器运行 `Runnable` 进程
- 通过 `Context` 暴露受控 syscall
- 让 `SysWrite` 通过 kernel 输出
- 模拟进程生命周期：`Fork`、`Exit`、`Wait`、zombie 回收

暂时不追求真实硬件、真实并发、抢占式调度、虚拟内存或完整 Unix `fork()`。

## 项目结构

```text
.
├── cmd/toykernel              # 手动运行 toy kernel 的入口
├── internal/kernel            # 你主要实现的 kernel 代码
│   ├── kernel.go              # Kernel、调度器、进程表、生命周期逻辑
│   ├── process.go             # PID、Process、ProcessState、Program
│   ├── syscall.go             # Context 暴露给用户程序的 syscall 入口
│   └── kernel_test.go         # 练习验收测试
└── docs
    ├── implementation-guide.md
    └── step-2-process-lifecycle.md
```

## 基本命令

运行测试：

```bash
go test ./...
```

运行示例：

```bash
go run ./cmd/toykernel
```

每完成一个小任务都跑一次测试。测试失败时，先读失败信息，再看对应 TODO 和文档路线。

## 练习方式

建议按这个节奏推进：

1. 先读本章目标，不看老项目实现
2. 写一个最小测试或打开已有测试
3. 只实现让当前测试通过的代码
4. 跑 `go test ./...`
5. 整理命名和边界
6. 卡住时再对照老项目，但不要整段复制

判断自己是否真的掌握：不看参考代码时，你能画出“谁持有什么状态、谁调用谁、状态怎么变化”。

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

完成后你应该能解释：

- `Kernel` 为什么持有进程表
- `Process` 为什么不是普通函数本身
- `Context` 为什么不直接暴露完整 `Kernel`
- `Run`、`nextRunnableProcess`、`runProcess` 分别负责什么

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

完成后你应该能解释：

- 为什么子进程退出后不是立刻消失，而是先变成 `Zombie`
- 为什么父进程需要 `Wait`
- 为什么 `Exit` 后面的用户代码不应该继续执行
- 为什么这个项目里的 `Fork` 是教学版，不是真 Unix `fork()`

详细路线见 [docs/step-2-process-lifecycle.md](docs/step-2-process-lifecycle.md)。

## 和老项目的关系

老项目 `go-linux-001-lab` 是参考实现，会继续向后推进。

练习项目 `go-linux-001-lab-practice` 是你的实现空间。这里允许测试暂时失败，允许代码先粗糙再修正，但每一章结束时应该恢复到：

- `go test ./...` 通过
- 代码职责清楚
- 你能口头解释核心流程

如果你想要我检查你的实现，可以直接说：

```text
帮我 review 练习项目
```

## 约定

这个项目由你自己实现。我会负责：

- 维护老项目 `go-linux-001-lab`
- 看你的实现并指出问题
- 在你卡住时只给提示，尽量不直接替你写答案
