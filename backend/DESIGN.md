# TaskFlow 后端设计文档

> 版本 v1.0 · 2026-03-24

---

## 一、技术选型

| 组件 | 技术 | 说明 |
|------|------|------|
| 语言 | Go 1.21+ | |
| Web 框架 | Gin | 高性能、业界主流、中间件丰富 |
| ORM | GORM | Go ORM 首选，支持 MySQL |
| 数据库 | MySQL 8.0 | 10.150.64.179:3309 |
| 缓存/消息 | Redis (可选) | 本期暂不使用 |
| 实时通知 | Server-Sent Events (SSE) | 轻量、无需 WebSocket，适合单向推送 |
| 测试 | standard Go testing + httptest | 单元测试 + 集成测试 |
| E2E | Go + httptest | 端到端 HTTP 测试 |
| 图片存储 | 本地文件系统 | /uploads 目录，数据库存路径 |

---

## 二、数据模型

### 2.1 Task 表

```sql
CREATE TABLE tasks (
    id          VARCHAR(36)  PRIMARY KEY,   -- nanoid
    title       VARCHAR(255) NOT NULL,
    description TEXT,
    priority    ENUM('high', 'medium', 'low') NOT NULL DEFAULT 'medium',
    status      ENUM('todo', 'inprogress', 'done') NOT NULL DEFAULT 'todo',
    tags        JSON,                        -- ["前端", "bug"]
    images      JSON,                        -- ["http://xxx/uploads/abc.jpg"]
    created_at  DATETIME(3) NOT NULL,
    updated_at  DATETIME(3) NOT NULL
);
```

### 2.2 预置标签

前端固定提供以下标签选项：前端、后端、设计、测试、文档、部署、bug、需求

用户也可自由输入自定义标签。

---

## 三、API 设计

### 3.1 REST API

| 方法 | 路径 | 描述 | 请求体 | 响应 |
|------|------|------|--------|------|
| GET | `/api/tasks` | 获取所有任务 | - | `Task[]` |
| POST | `/api/tasks` | 创建任务 | `CreateTaskRequest` | `Task` |
| PUT | `/api/tasks/:id` | 全量更新任务 | `UpdateTaskRequest` | `Task` |
| DELETE | `/api/tasks/:id` | 删除任务 | - | `204 No Content` |
| PATCH | `/api/tasks/:id/status` | 修改状态 | `{ "status": "done" }` | `Task` |

#### 请求体结构

```go
// POST /api/tasks
type CreateTaskRequest struct {
    Title       string   `json:"title" binding:"required"`
    Description string   `json:"description"`
    Priority    string   `json:"priority"`           // default: "medium"
    Status      string   `json:"status"`             // default: "todo"
    Tags        []string `json:"tags"`
    Images      []string `json:"images"`             // 上传后返回的 URL
}

// PUT /api/tasks/:id
type UpdateTaskRequest struct {
    Title       string   `json:"title"`
    Description string   `json:"description"`
    Priority    string   `json:"priority"`
    Status      string   `json:"status"`
    Tags        []string `json:"tags"`
    Images      []string `json:"images"`
}
```

#### 响应结构

```go
type Task struct {
    ID          string   `json:"id"`
    Title       string   `json:"title"`
    Description string   `json:"description"`
    Priority    string   `json:"priority"`
    Status      string   `json:"status"`
    Tags        []string `json:"tags"`
    Images      []string `json:"images"`
    CreatedAt   string   `json:"createdAt"`  // ISO 8601
    UpdatedAt   string   `json:"updatedAt"` // ISO 8601
}

type ErrorResponse struct {
    Error string `json:"error"`
}
```

### 3.2 图片上传

| 方法 | 路径 | 描述 | 请求体 | 响应 |
|------|------|------|--------|------|
| POST | `/api/upload` | 上传图片（单文件） | `multipart/form-data`, field=`file` | `{ "url": "http://..." }` |

- 支持 paste（base64）、file input、drag-and-drop 三种方式上传
- 存储到 `backend/uploads/` 目录，文件名为 nanoid
- 响应返回可访问的 URL 路径

### 3.3 实时更新（SSE）

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/api/events` | SSE 流，监听任务变更通知 |

SSE 事件格式：
```
event: task_created
data: {"task": {...}}

event: task_updated
data: {"task": {...}}

event: task_deleted
data: {"id": "xxx"}

event: ping
data: {"time": "..."}
```

前端收到非 ping 事件时，弹出提示「任务列表有更新，已刷新」并重新获取数据。

---

## 四、服务端架构

```
backend/
├── main.go              # 入口、路由注册、优雅关闭
├── config/
│   └── config.go        # 配置结构体（从环境变量/配置文件读取）
├── handler/
│   ├── task.go          # Task REST API handlers
│   ├── upload.go        # 图片上传 handler
│   └── events.go        # SSE handler
├── service/
│   └── task.go          # 业务逻辑层
├── repository/
│   └── task.go          # 数据库操作层（GORM）
├── model/
│   └── task.go          # 数据模型
├── middleware/
│   └── cors.go          # CORS 中间件
├── sse/
│   └── broadcaster.go   # SSE 全局广播器
├── upload/
│   └── storage.go        # 本地文件存储
└── tests/
    ├── handler_test.go   # Handler 层单元测试
    └── e2e_test.go       # 端到端测试
```

---

## 五、配置

`config.yaml` 或环境变量：

```yaml
server:
  host: "0.0.0.0"
  port: 8080
  upload_dir: "./uploads"

database:
  host: "10.150.64.179"
  port: 3309
  user: "root"
  password: "123456"
  name: "taskflow"
  max_open_conns: 25
  max_idle_conns: 5
  conn_max_lifetime: 5m
```

---

## 六、前端适配

### 6.1 API Base URL
- 开发环境 Vite proxy 转发 `/api/*` -> `http://localhost:8080/api/*`
- 生产环境同上或配置 `VITE_API_BASE`

### 6.2 数据获取
- `useEffect` 初始化时调用 `GET /api/tasks`
- 替换 localStorage 读写为 API 调用

### 6.3 图片上传
- 编辑/新建模态框中，在描述字段下方添加图片上传区域
- 支持三种上传方式：
  - **粘贴**：监听 paste 事件，提取 clipboard data 中的图片
  - **点击选择**：`<input type="file" accept="image/*">`
  - **拖拽上传**：监听 dragover/drop 事件
- 上传后展示缩略图，保存到 task.images 字段
- 显示已上传图片的删除按钮

### 6.4 标签选项
- 新增预设标签：**bug**、**需求**
- 完整预设标签：前端、后端、设计、测试、文档、部署、bug、需求

### 6.5 实时更新
- 页面加载时建立 SSE 连接 `GET /api/events`
- 收到 `task_created` / `task_updated` / `task_deleted` 事件时，弹出 Toast 提示「任务列表有更新，已刷新」
- 自动重新获取任务列表
- 连接断开时自动重连（带指数退避）
- SSE 连接在组件卸载时关闭

---

## 七、测试策略

### 7.1 单元测试（handler）
- `GET /api/tasks` - 返回所有任务、空列表
- `POST /api/tasks` - 正常创建、缺少必填字段
- `PUT /api/tasks/:id` - 正常更新、不存在的 ID
- `DELETE /api/tasks/:id` - 正常删除、不存在的 ID
- `PATCH /api/tasks/:id/status` - 状态转换、非法状态值
- 图片上传 - 正常上传、非法文件类型、空文件

### 7.2 集成测试
- 数据库初始化 + 全流程 CRUD
- 并发写入一致性

### 7.3 E2E 测试
- 启动真实 HTTP server + 真实 MySQL
- 完整业务流程：创建 -> 编辑 -> 改状态 -> 删除
- 图片上传全流程

### 7.4 故意失败的测试
以下场景设计故意失败的测试（验证测试框架本身可用）：
- 更新不存在的任务返回 200（实际应为 404）
- 上传超过限制大小的文件成功（实际应失败）

---

## 八、待确认事项

- [x] 无需用户认证，所有人可见
- [x] Redis 本期不使用
- [x] 图片上传：paste + file select + drag-drop，存本地
- [x] 新增预设标签 bug、需求
- [x] SSE 实时通知
- [x] 前端一并适配
- [x] 单元测试 + E2E 测试，含故意失败的测试

---

## 九、里程碑

1. 项目结构 + 配置 + 数据模型
2. REST API 实现（CRUD）
3. 图片上传
4. SSE 实时通知
5. 前端适配
6. 测试（单元 + E2E，含失败测试）
7. 设计文档（本文档）
