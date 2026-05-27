# go-linux-001-lab-practice

这是 `go-linux-001-lab` 的练习版。

目标不是照抄老项目，而是自己实现一个最小 toy kernel：

- 创建 `Kernel`
- 创建 `Process`
- 管理进程状态
- 用调度器运行 `Runnable` 进程
- 通过 `Context` 暴露受控 syscall
- 让 `SysWrite` 通过 kernel 输出

## 怎么练

先运行测试：

```bash
go test ./...
```

第一次测试应该失败。按失败信息和代码里的 `TODO` 逐步实现。

建议顺序：

1. 实现 `New` 和 `NewWithOutput`
2. 实现 `Spawn`
3. 实现 `Run`
4. 实现 `nextRunnableProcess`
5. 实现 `runProcess`
6. 实现 `Context.PID`
7. 实现 `Context.SysWrite`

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
