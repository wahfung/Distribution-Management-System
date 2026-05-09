# 分发管理系统

Go + Vue 3 + Element Plus 构建的分发服务器，用于管理站点列表、创建升级任务、通过 WebSocket 通知客户端下载文件并执行 SQL。

## 快速启动

### 本地启动

环境要求：

- Go 1.22+
- Node.js 20+ 和 npm

```bash
cd frontend
npm install
npm run build
cd ..

mkdir -p backend/cmd/server/frontend
rm -rf backend/cmd/server/frontend/dist
cp -R frontend/dist backend/cmd/server/frontend/dist

cd backend
go run ./cmd/server
```

访问 http://localhost:8080

### 前端开发模式

后端服务启动后，可以另开终端运行 Vite 开发服务：

```bash
cd frontend
npm install
npm run dev
```

## 方便测试
1. 启动服务后，打开浏览器控制台连接 WebSocket：
``` js

  const ws = new WebSocket('ws://localhost:8080/ws')
  ws.onmessage = (e) => console.log('收到:', e.data)
  ws.onopen = () => {
    ws.send(JSON.stringify({type: 'register', ip: '192.168.1.101'}))
    console.log('已注册')
  }
  
```

2. 在下发列表页面，找到 site_ip 为 192.168.1.101 的记录，点击"设为待下发"
3. 等待 5 秒（config.ini 中 interval = 5），dispatch_service 轮询
4. 模拟客户端回报结果：
``` js

  ws.send(JSON.stringify({type: 'result', issue_id: 4, success: true, log: '执行成功'}))

```

## 功能

- **站点管理** - 增删改查站点（IP + 名称）
- **任务管理** - 创建升级任务，上传应用包和 SQL 文件
- **下发管理** - 查看下发状态，手动触发下发，查看执行日志
- **WebSocket** - 实时推送下发指令，接收客户端反馈

## 技术栈

| 层 | 选型 |
|---|---|
| HTTP 框架 | Gin |
| ORM | GORM + SQLite |
| WebSocket | gorilla/websocket |
| 配置 | go-ini |
| 日志 | Zap |
| 前端 | Vue 3 + Element Plus |
| 构建 | npm 构建前端，go:embed 嵌入前端静态资源 |

## WebSocket 协议

客户端连接 `ws://localhost:8080/ws` 后发送注册消息：

```json
{"type": "register", "ip": "192.168.1.101"}
```

服务端下发指令：

```json
{"type": "dispatch", "task_id": 1, "issue_id": 1, "version": "1.0.1", "download_url": "/static/uploads/1.0.1/"}
```

客户端反馈结果：

```json
{"type": "result", "issue_id": 1, "success": true, "log": "执行成功"}
```

## 配置

编辑 `backend/config.ini`：

```ini
[server]
http_port = 8080

[database]
path = ./data/dispatch.db

[dispatch]
interval = 5

[upload]
dir = ./uploads
```

## 目录结构

```
backend/
  cmd/server/main.go           # 入口
  internal/
    config/                    # INI 配置解析
    handler/                   # HTTP 处理器
    service/                   # 业务逻辑
    websocket/                 # WebSocket Hub + 客户端管理
    middleware/                # CORS + 日志中间件
    router/                    # 路由注册
  config.ini                   # 服务器配置
database/
  model/                       # GORM 模型
  database.go                  # 数据库初始化 + 迁移
  seed.go                      # 种子数据
frontend/                      # Vue 3 + Element Plus 前端
```
