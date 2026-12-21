# 到期资源删除记录 实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 已到期（到期日早于今天）的服务器/域名记录支持从列表删除本地快照记录（不动云端）。

**Architecture:** 纯本地删除：后端新增 `DELETE /api/servers/:id` 与 `DELETE /api/domains/:id`，service 层校验"仅已到期可删"；前端在两个列表页对已到期行显示删除按钮（modal 二次确认）。云上还在的资源下次同步会重新 upsert（用户已接受）。

**Tech Stack:** Go (Gin) + GORM/SQLite（glebarez 纯 Go 驱动）、React 18 + AntD 5。

**Spec:** 本次会话内与用户确认的短设计（方案 1：只删本地记录；范围：服务器 + 域名；仅已到期可删，后端校验；写操作日志）。

## Global Constraints

- 用户-facing 文案一律中文
- 提交信息不含任何 AI 署名（不加 Co-Authored-By / Generated with），作者已配置为 chenpan
- 仓库无测试套件 / lint 配置；验证 = `go vet ./...` + `go build ./...`（backend）、`pnpm build`（frontend，含 tsc --noEmit）；唯一例外：Task 1 新建的 model 纯函数测试（go test 可直接跑）
- 完成后自动 commit + push（Gitee）+ 发布到线上 demo（https://cloud.aicms.com.cn，见 Task 4）；只 add 本次改动的文件
- 域名的 `expiry_date` 可能是 RFC3339 带时间后缀（阿里/腾讯 ExpirationDate 未走 NormalizeExpiryDate）；服务器的已由 `cloud.NormalizeExpiryDate` 规整为 `YYYY-MM-DD` —— **到期判断必须先截取前 10 位再解析**

## Review Focus

1. **域名 expiry_date 带时间后缀**（如 `2020-01-01T16:00:00Z`）：若直接 `time.Parse("2006-01-02", 全串)` 会解析失败而误判"未到期"→ 期望：截前 10 位后判定为已过期，允许删除。（Task 1 测试步骤覆盖）
2. **空到期日**（按量付费服务器、异常数据）：期望：前端不显示删除按钮，后端拒绝删除（"无到期日"）。（Task 1 测试步骤覆盖：`ExpiryDateExpired("") == false`）
3. **今日到期**（daysUntil == 0）：期望：视为未到期，不可删。（Task 1 测试步骤覆盖）
4. **删除不存在的 ID / 已被同步重建的 ID**：期望：返回业务错误"记录不存在"，不 panic、不 500。（Task 1 手工验证步骤覆盖）
5. **前端删除后列表刷新**：期望：删除成功后 message 提示 + 列表刷新，当前页数据为空时自动回到上一页不是硬性要求，但 total 减少要正确反映。（Task 2 手工验证步骤覆盖）

---

### Task 1: 后端删除接口（model 判定 + repo + service + handler + 路由）

**Files:**
- Create: `backend/internal/model/expiry.go`
- Test: `backend/internal/model/expiry_test.go`
- Modify: `backend/internal/repository/server.go`（文件末尾追加 Delete）
- Modify: `backend/internal/repository/domain.go`（文件末尾追加 Delete）
- Modify: `backend/internal/service/server.go`（追加 Delete）
- Modify: `backend/internal/service/domain.go`（追加 Delete）
- Modify: `backend/internal/api/handler/server.go`（追加 DeleteServer）
- Modify: `backend/internal/api/handler/domain.go`（追加 DeleteDomain）
- Modify: `backend/internal/api/router.go:57-65`（servers/domains 路由组加 DELETE）

**Interfaces:**
- Consumes: 现有 `ServerRepository.FindByID` / `DomainRepository.FindByID`、`model.Server.ExpiryDate` / `model.Domain.ExpiryDate`（string，`YYYY-MM-DD` 或 RFC3339）
- Produces:
  - `model.ExpiryDateExpired(s string) bool`（到期日早于今天 = true；空串/解析失败 = false）
  - `(r *ServerRepository) Delete(id uint) error`、`(r *DomainRepository) Delete(id uint) error`
  - `(s *ServerService) Delete(id uint) error`、`(s *DomainService) Delete(id uint) error`
  - 路由 `DELETE /api/servers/:id`、`DELETE /api/domains/:id`
- 复用现有 handler 辅助：`FailMsg(c, ...)` / `JSON(c, ...)` / `h.recordOp(c, action, target, detail, status)`

- [ ] **Step 1: 写失败测试 `backend/internal/model/expiry_test.go`**

```go
package model

import "testing"

func TestExpiryDateExpired(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"", false},                                  // 无到期日（按量付费）不可删
		{"garbage", false},                           // 解析失败视为未到期
		{"2000-01-01", true},                         // 纯日期已过期
		{"2000-01-01T16:00:00Z", true},               // RFC3339 带时间后缀，截前 10 位
		{"2999-12-31", false},                        // 未来日期
	}
	for _, c := range cases {
		if got := ExpiryDateExpired(c.in); got != c.want {
			t.Errorf("ExpiryDateExpired(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
```

（"今日到期不可删"依赖当天日期，纯函数测试不钉这一天；由实现保证 `days < 0` 才为 true。）

- [ ] **Step 2: 跑测试确认失败**

Run（在 `backend/` 目录）: `go test ./internal/model/ -run TestExpiryDateExpired`
Expected: FAIL（`undefined: ExpiryDateExpired`）

- [ ] **Step 3: 实现 `model.ExpiryDateExpired`（新建 `backend/internal/model/expiry.go`）**

```go
package model

import "time"

// ExpiryDateExpired 判断到期日是否已过期（早于今天）。
// expiry_date 可能是 YYYY-MM-DD 或 RFC3339 带时间后缀，统一截取前 10 位解析；
// 空串 / 解析失败视为未到期（不可删除）。
func ExpiryDateExpired(s string) bool {
	if len(s) < 10 {
		return false
	}
	t, err := time.Parse("2006-01-02", s[:10])
	if err != nil {
		return false
	}
	return t.Before(time.Now().Truncate(24 * time.Hour))
}
```

- [ ] **Step 4: 跑测试确认通过**

Run: `go test ./internal/model/ -run TestExpiryDateExpired`
Expected: PASS

- [ ] **Step 5: repo 追加 Delete**

`backend/internal/repository/server.go` 末尾：

```go
// Delete 删除本地缓存的服务器记录（不动云端）
func (r *ServerRepository) Delete(id uint) error {
	return r.db.Delete(&model.Server{}, id).Error
}
```

`backend/internal/repository/domain.go` 末尾：

```go
// Delete 删除本地缓存的域名记录（不动云端）
func (r *DomainRepository) Delete(id uint) error {
	return r.db.Delete(&model.Domain{}, id).Error
}
```

- [ ] **Step 6: service 追加 Delete（含到期校验）**

`backend/internal/service/server.go` 末尾追加（文件需新增 `import "time"`? 不需要——ExpiryDateExpired 在 model 包；需新增 `"cloudmanager/internal/model"` 已有）：

```go
// Delete 删除已到期服务器的本地记录；仅到期日早于今天（且有到期日）的记录可删
func (s *ServerService) Delete(id uint) error {
	srv, err := repository.NewServerRepository(s.db).FindByID(id)
	if err != nil {
		return errors.New("服务器不存在")
	}
	if srv.ExpiryDate == "" {
		return errors.New("该服务器无到期日（按量付费），不可删除记录")
	}
	if !model.ExpiryDateExpired(srv.ExpiryDate) {
		return errors.New("仅已到期的服务器可删除记录")
	}
	return repository.NewServerRepository(s.db).Delete(id)
}
```

`backend/internal/service/domain.go` 末尾追加（需新增 `import "errors"`）：

```go
// Delete 删除已到期域名的本地记录；仅到期日早于今天（且有到期日）的记录可删
func (s *DomainService) Delete(id uint) error {
	d, err := repository.NewDomainRepository(s.db).FindByID(id)
	if err != nil {
		return errors.New("域名不存在")
	}
	if d.ExpiryDate == "" {
		return errors.New("该域名无到期日，不可删除记录")
	}
	if !model.ExpiryDateExpired(d.ExpiryDate) {
		return errors.New("仅已到期的域名可删除记录")
	}
	return repository.NewDomainRepository(s.db).Delete(id)
}
```

- [ ] **Step 7: handler 追加 DeleteServer / DeleteDomain**

`backend/internal/api/handler/server.go` 末尾追加（风格对齐 `handler/dns_record.go` 的 DeleteDNSRecord）：

```go
// DeleteServer 删除已到期服务器的本地记录
func (h *H) DeleteServer(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.Svc.Server.Delete(uint(id)); err != nil {
		h.recordOp(c, "server.delete", c.Param("id"), err.Error(), "failed")
		FailMsg(c, err.Error())
		return
	}
	h.recordOp(c, "server.delete", c.Param("id"), "删除到期服务器记录", "success")
	JSON(c, gin.H{"success": true})
}
```

`backend/internal/api/handler/domain.go` 末尾追加：

```go
// DeleteDomain 删除已到期域名的本地记录
func (h *H) DeleteDomain(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.Svc.Domain.Delete(uint(id)); err != nil {
		h.recordOp(c, "domain.delete", c.Param("id"), err.Error(), "failed")
		FailMsg(c, err.Error())
		return
	}
	h.recordOp(c, "domain.delete", c.Param("id"), "删除到期域名记录", "success")
	JSON(c, gin.H{"success": true})
}
```

- [ ] **Step 8: 注册路由 `backend/internal/api/router.go`**

servers 组（`auth.POST("/servers/:id/action", ...)` 附近）加一行：

```go
			auth.DELETE("/servers/:id", h.DeleteServer)
```

domains 组（`auth.GET("/domains/:id", ...)` 之后）加一行：

```go
			auth.DELETE("/domains/:id", h.DeleteDomain)
```

- [ ] **Step 9: 编译验证**

Run（在 `backend/`）: `go vet ./... && go build ./...`
Expected: 均无输出、退出码 0

- [ ] **Step 10: Commit**

```bash
git add backend/internal/model/expiry.go backend/internal/model/expiry_test.go backend/internal/repository/server.go backend/internal/repository/domain.go backend/internal/service/server.go backend/internal/service/domain.go backend/internal/api/handler/server.go backend/internal/api/handler/domain.go backend/internal/api/router.go
git commit -m "feat: 到期服务器/域名支持删除本地记录（后端 DELETE 接口，仅已到期可删）"
```

---

### Task 2: 前端删除按钮（Servers / Domains 页 + API 封装 + 操作日志文案）

**Files:**
- Modify: `frontend/src/api/index.ts`（serverApi / domainApi 各加 remove）
- Modify: `frontend/src/utils/format.ts:149-163`（ACTION_LABELS 加两项）
- Modify: `frontend/src/pages/Servers.tsx`（操作列加删除按钮 + doDelete）
- Modify: `frontend/src/pages/Domains.tsx`（操作列加删除按钮 + doDelete，需引入 App.useApp）

**Interfaces:**
- Consumes: Task 1 的 `DELETE /api/servers/:id`、`DELETE /api/domains/:id`（响应 `{code:0,...}`，client.ts 已解包）
- Produces:
  - `serverApi.remove(id: number)`、`domainApi.remove(id: number)`
  - ACTION_LABELS 键：`'server.delete'`（"删除服务器记录"）、`'domain.delete'`（"删除域名记录"）
- 删除按钮显示条件：`r.expiry_date && daysUntil(r.expiry_date) < 0`（`daysUntil` 已在两页引入）

- [ ] **Step 1: api/index.ts 加封装**

`serverApi`（`frontend/src/api/index.ts:113-124`）内追加：

```ts
  remove: (id: number) => client.delete(`/servers/${id}`),
```

`domainApi`（`frontend/src/api/index.ts:134-138`）内追加：

```ts
  remove: (id: number) => client.delete(`/domains/${id}`),
```

- [ ] **Step 2: ACTION_LABELS 加文案（frontend/src/utils/format.ts）**

在 `'dns.delete': '删除解析',` 之后追加：

```ts
  'server.delete': '删除服务器记录',
  'domain.delete': '删除域名记录',
```

- [ ] **Step 3: Servers.tsx 加删除按钮**

1. `@ant-design/icons` 引入处追加 `DeleteOutlined`。
2. `doBatch` 函数之后新增：

```tsx
  const doDelete = (record: Server) => {
    modal.confirm({
      title: '删除到期记录',
      content: `将删除服务器「${displayName(record)}」(${record.instance_id}) 的本地记录，不影响云上资源；若云上仍存在该实例，下次同步会重新出现。`,
      okText: '删除',
      cancelText: '取消',
      okButtonProps: { danger: true },
      onOk: async () => {
        await serverApi.remove(record.id)
        message.success('已删除到期记录')
        load()
      },
    })
  }
```

3. 操作列（`frontend/src/pages/Servers.tsx:374-420`）WebShell 按钮之后追加，同时该列 `width: 140` 改为 `width: 180`：

```tsx
          {r.expiry_date && daysUntil(r.expiry_date) < 0 && (
            <Tooltip title="删除到期记录">
              <Button
                type="link"
                size="small"
                danger
                icon={<DeleteOutlined />}
                onClick={() => doDelete(r)}
              />
            </Tooltip>
          )}
```

- [ ] **Step 4: Domains.tsx 加删除按钮**

1. antd 引入追加 `App`；icons 追加 `DeleteOutlined`；`import { domainApi } from '../api'` 保持不变。
2. 组件体内加 `const { message, modal } = App.useApp()`（与 Servers.tsx:73 写法一致）。
3. `load` 的 useEffect 之后新增：

```tsx
  const doDelete = (record: Domain) => {
    modal.confirm({
      title: '删除到期记录',
      content: `将删除域名「${record.domain_name}」的本地记录，不影响云上域名；若云上仍存在该域名，下次同步会重新出现。`,
      okText: '删除',
      cancelText: '取消',
      okButtonProps: { danger: true },
      onOk: async () => {
        await domainApi.remove(record.id)
        message.success('已删除到期记录')
        load()
      },
    })
  }
```

4. 操作列（`frontend/src/pages/Domains.tsx:84-93`）「解析记录」按钮之后追加，同时该列 `width: 120` 改为 `width: 170`：

```tsx
        {r.expiry_date && daysUntil(r.expiry_date) < 0 && (
          <Tooltip title="删除到期记录">
            <Button type="link" size="small" danger icon={<DeleteOutlined />} onClick={() => doDelete(r)} />
          </Tooltip>
        )}
```

（antd 引入处需追加 `Tooltip`。）

- [ ] **Step 5: 编译验证**

Run（在 `frontend/`）: `pnpm build`
Expected: tsc --noEmit 无类型错误，vite build 成功产出 dist/

- [ ] **Step 6: Commit**

```bash
git add frontend/src/api/index.ts frontend/src/utils/format.ts frontend/src/pages/Servers.tsx frontend/src/pages/Domains.tsx
git commit -m "feat: 服务器/域名列表对已到期记录显示删除按钮"
```

---

### Task 3: 提交推送 + 发布线上 demo

**Files:** 无新改动（构建产物 + 部署）

**Interfaces:**
- Consumes: Task 1/2 已提交的代码；前端构建产物需拷入 `backend/internal/webui/dist`（embed 进二进制）
- Produces: https://cloud.aicms.com.cn 新版本生效

- [ ] **Step 1: 推送**

```bash
git push
```

（远程为 Gitee，master 直接开发，与既有发布流程一致。）

- [ ] **Step 2: 前端构建产物拷入 embed 目录**

Run（在仓库根，PowerShell）:

```powershell
Remove-Item -Recurse -Force backend\internal\webui\dist
New-Item -ItemType Directory -Force backend\internal\webui\dist | Out-Null
Copy-Item -Recurse -Force frontend\dist\* backend\internal\webui\dist\
```

- [ ] **Step 3: 交叉编译 Linux 二进制**

Run（在 `backend/`）:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /tmp/cloud-manager.linux .
```

Expected: 退出码 0

- [ ] **Step 4: 上传并重启服务**

```bash
scp /tmp/cloud-manager.linux root@47.251.190.38:/opt/cloudmanager/cloud-manager.new
ssh root@47.251.190.38 '
  cp -p /opt/cloudmanager/cloud-manager /opt/cloudmanager/cloud-manager.bak-$(date +%Y%m%d-%H%M%S) &&
  mv -f /opt/cloudmanager/cloud-manager.new /opt/cloudmanager/cloud-manager &&
  systemctl restart cloudmanager && systemctl is-active cloudmanager'
```

- [ ] **Step 5: 线上验证**

```bash
# 未登录删除接口应 401
curl -s -o /dev/null -w '%{http_code}\n' -X DELETE https://cloud.aicms.com.cn/api/servers/1
# 页面可访问
curl -sI https://cloud.aicms.com.cn | head -1
```

Expected: 401 与 HTTP/2 200。登录后（admin）在有已到期服务器/域名的账号上点删除按钮，确认记录消失且操作日志出现"删除到期xxx记录"。

- [ ] **Step 6: 回滚预案（仅验证失败时执行）**

```bash
ssh root@47.251.190.38 'ls -t /opt/cloudmanager/cloud-manager.bak-* | head -1'  # 找最近备份
ssh root@47.251.190.38 'mv /opt/cloudmanager/cloud-manager.bak-<时间戳> /opt/cloudmanager/cloud-manager && systemctl restart cloudmanager'
```
