# Implementation Guide

这份 guide 只描述思考路径，不给完整答案。

## Step 1: Kernel Boot + Scheduler

你要把下面这条运行链路写出来：

```text
New Kernel
-> Spawn init Process
-> Run scheduler
-> find Runnable process
-> mark Running
-> create Context
-> call Program
-> Context calls back into Kernel for syscall
-> mark Exited
-> halt when no Runnable process remains
```

## 类型边界

`Kernel` 应该负责全局资源：

- 下一个 PID
- 进程表
- 输出位置

`Process` 应该负责单个进程的信息：

- PID
- Name
- State
- Program

`Context` 应该是用户程序能看到的受控入口：

- 可以获取当前 PID
- 可以发起 `SysWrite`
- 不应该暴露完整 `Kernel`

## 不要急着优化

第一版只要做到：

- 所有测试通过
- 代码能读懂
- 每个类型职责清楚

暂时不要实现 goroutine、真实并发、抢占式调度、文件系统或内存管理。

下一步进入 [Step 2: Process Lifecycle](step-2-process-lifecycle.md)。
