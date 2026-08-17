# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

帮我排查工单闭环之后储能舱回不到运行状态的问题，先不要修改代码。

流程：cabin-1 报一级异常（舱被冻结）→ 按这条异常开维修工单（舱转 maintenance）→ 开工 → 提交复核 → 指派的检修员签字复核 → 关闭工单。关闭返回成功，工单 state=closed。

但闭环的收尾一件都没做：

- 这条一级异常还停在 reported，resolved_at 一直是零值，值班台上永远挂着一条未解除的一级异常；
- cabin-1 状态卡在 maintenance，不是 operational；
- 再给 cabin-1 派巡检直接被拒：cabin is already engaged in another operation。

只能重启进程或手工改数据才能绕过。对比：不关联异常（anomaly_id 为空）的工单关闭没有这个问题。

请定位是哪个 Go 文件、哪个符号的什么行为导致关闭工单后这一串收尾动作不执行，说明完整的因果链，并给出实际的代码阅读或定向复现证据。这一轮只要诊断结论，请先不要改动仓库里的代码。

## 含 Bug 版本

- 仓库：11DingKing/go-eb409f-t009-05
- 仓库地址：https://github.com/11DingKing/go-eb409f-t009-05.git
- parent SHA：5de622771c742dead6deb77aad9f099aa659a748

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-eb409f-t009-05.git bug-repro
cd bug-repro
git checkout --detach 5de622771c742dead6deb77aad9f099aa659a748
go test ./... -run "^TestWorkOrder_ClosureReleasesCabinAndAnomaly$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./... -run "^TestWorkOrder_ClosureReleasesCabinAndAnomaly$" -count=1 -v
?   	github.com/ejinagrid/ejinagrid/cmd/ejinagrid	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/api	0.065s [no tests to run]
?   	github.com/ejinagrid/ejinagrid/internal/clock	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/domain	0.037s [no tests to run]
=== RUN   TestWorkOrder_ClosureReleasesCabinAndAnomaly
    workorder_closure_test.go:48: anomaly state = reported, want resolved once the work order closed
    workorder_closure_test.go:51: anomaly resolved_at must be recorded on closure
    workorder_closure_test.go:59: cabin status = maintenance, want operational once the work order closed
    workorder_closure_test.go:63: dispatching the next inspection after closure: cabin is already engaged in another operation
--- FAIL: TestWorkOrder_ClosureReleasesCabinAndAnomaly (0.01s)
FAIL
FAIL	github.com/ejinagrid/ejinagrid/internal/service	0.060s
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/store	0.043s [no tests to run]
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/worker	0.042s [no tests to run]
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./... -run "^TestWorkOrder_ClosureReleasesCabinAndAnomaly$" -count=1 -v
?   	github.com/ejinagrid/ejinagrid/cmd/ejinagrid	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/api	0.003s [no tests to run]
?   	github.com/ejinagrid/ejinagrid/internal/clock	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/domain	0.002s [no tests to run]
=== RUN   TestWorkOrder_ClosureReleasesCabinAndAnomaly
    workorder_closure_test.go:48: anomaly state = reported, want resolved once the work order closed
    workorder_closure_test.go:51: anomaly resolved_at must be recorded on closure
    workorder_closure_test.go:59: cabin status = maintenance, want operational once the work order closed
    workorder_closure_test.go:63: dispatching the next inspection after closure: cabin is already engaged in another operation
--- FAIL: TestWorkOrder_ClosureReleasesCabinAndAnomaly (0.00s)
FAIL
FAIL	github.com/ejinagrid/ejinagrid/internal/service	0.003s
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/store	0.003s [no tests to run]
testing: warning: no tests to run
PASS
ok  	github.com/ejinagrid/ejinagrid/internal/worker	0.002s [no tests to run]
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

准确定位 internal/service/workorder.go 的 (*Dispatch).CloseWorkOrder
说明关闭前状态的取值点被放到 (*WorkOrder).Close 之后、导致该值恒为 domain.WorkOrderClosed、`prev != domain.WorkOrderClosed` 恒假、(*Dispatch).ResolveAnomaly 永不执行的完整因果链，并串起异常未解除、舱停留 CabinStatusMaintenance、后续派巡检返回 domain.ErrCabinBusy 三个现象
结论有代码阅读或定向复现证据（如 go test ./... -run '^TestWorkOrder_ClosureReleasesCabinAndAnomaly$' -count=1 -v）；目标仓库保持零改动
