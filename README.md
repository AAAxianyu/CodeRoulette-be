# CodeRoulette Backend

> CodeRoulette 是一个面向程序员的 实时对战平台，支持 匹配、解题、观战、战报分析 等功能。本仓库为 后端服务，采用 Go + gRPC/REST + PostgreSQL + Redis + Kafka + Docker 沙盒 技术栈，实现可扩展的分布式后端。

🚀 功能特性

用户系统：注册、登录、资料更新、排行榜

- **用户系统**：注册、登录、资料更新、排行榜
- **匹配系统**：匹配池、队列调度、自定义房间、技能卡机制
- **对战系统**：代码提交、实时判题、状态同步
- **题目系统**：题库 CRUD、随机出题、难度分级
- **战报系统**：战报存储、AI 分析、对战回放
- **观战系统**：WebSocket 实时观战、弹幕评论
- **扩展功能**：消息队列解耦、AI 解读/生成题目、Prometheus 监控、ClickHouse 实时分析

## 📂 项目结构

```
CodeRoulette-be/
├── api/                    # gRPC proto & OpenAPI 定义
├── cmd/                    # 各个微服务入口
│   ├── battle/             # 对战服务
│   ├── gateway/            # 网关服务（API 聚合）
│   ├── judge/              # 判题服务
│   ├── match/              # 匹配服务
│   ├── problem/            # 题目服务
│   ├── spectator/          # 观战服务
│   └── user/               # 用户服务
│
├── deployments/            # 部署相关
│   ├── configs/            # 配置文件
│   ├── docker/             # Dockerfile
│   ├── helm/               # Helm Chart
│   └── k8s/                # K8s YAML
│
├── internal/               # 业务实现
│   ├── ai/                 # AI 模块（战报点评 / 题目生成）
│   ├── analytics/          # 实时统计（ClickHouse / Prometheus）
│   ├── config/             # 配置管理（Viper）
│   ├── database/           # 数据库初始化 & 迁移
│   ├── handlers/           # 公共 HTTP/GRPC Handler
│   ├── mq/                 # 消息队列（Kafka/NATS）
│   ├── sandbox/            # 代码沙盒执行（Docker/Firecracker）
│   ├── services/           # 各个核心业务模块
│   │   ├── judge/          # 判题逻辑
│   │   ├── match/          # 匹配逻辑
│   │   │   ├── dto/        # 数据传输对象
│   │   │   ├── engine/     # 匹配引擎
│   │   │   ├── handler/    # API Handler
│   │   │   ├── model/      # 领域模型
│   │   │   ├── pool/       # 匹配池实现
│   │   │   ├── repo/       # 数据存储访问
│   │   │   └── scheduler/  # 任务调度
│   │   ├── problem/        # 题目管理
│   │   ├── report/         # 战报管理
│   │   ├── skillcard/      # 技能卡逻辑
│   │   └── user/           # 用户管理
│   └── websocket/          # WebSocket 管理（对战/观战频道）
│
├── pkg/                    # 公共工具包
│   ├── auth/               # JWT/OAuth
│   ├── limiter/            # IP/用户流控
│   ├── logger/             # 日志封装
│   ├── middleware/         # 中间件（鉴权、限流、日志）
│   ├── types/              # 通用类型定义
│   └── utils/              # 工具函数
│
├── scripts/                # 脚本
│   ├── migrate.sh          # 数据库迁移
│   ├── seed_problems.go    # 初始化题库
│   └── load_test.sh        # 压测脚本
│
└── go.mod
```

## 🌐 API 路由

### 用户服务 `/user`

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | `/register` | 用户注册 |
| POST | `/login` | 用户登录 |
| GET | `/profile/:id` | 获取用户信息 |
| PUT | `/profile/:id` | 更新用户资料 |
| GET | `/rankings` | 获取排行榜 |

### 匹配服务 `/match`

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | `/join` | 进入匹配池 |
| DELETE | `/cancel` | 取消匹配 |
| POST | `/room/create` | 创建自定义房间 |
| POST | `/room/join/:id` | 加入房间 |

### 对战服务 `/battle`

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/status/:id` | 获取对战状态 |
| POST | `/submit/:id` | 提交代码 |
| POST | `/skill/:id/use` | 使用技能卡 |

### 题目服务 `/problem`

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/random` | 获取随机题目 |
| GET | `/:id` | 获取题目详情 |
| POST | `/create` | 新增题目（后台） |

### 战报服务 `/report`

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/battle/:id` | 获取战报 |
| GET | `/battle/:id/replay` | 获取回放数据 |
| GET | `/battle/:id/analysis` | AI 分析战报 |

### 观战服务 `/spectator`

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/live/:id` | 加入观战频道（WebSocket） |
| POST | `/comment/:id` | 发送弹幕 |

## 🔧 技术栈

| 分类 | 技术选型 | 说明 |
|------|----------|------|
| **语言** | Go 1.22+ | 高性能并发编程语言 |
| **框架** | Gin / gRPC | Web 框架和微服务通信 |
| **数据库** | PostgreSQL + GORM | 关系型数据库和 ORM |
| **缓存** | Redis | 内存数据库，用于缓存和会话 |
| **消息队列** | Kafka / NATS | 异步消息处理 |
| **判题沙盒** | Docker + seccomp/cgroup | 代码安全执行环境 |
| **监控** | Prometheus + Grafana | 系统监控和可视化 |
| **部署** | K8s + Helm + Istio | 容器编排和服务网格 |

## 🚀 快速开始

### 环境要求

- Go 1.22+
- Docker & Docker Compose
- PostgreSQL 14+
- Redis 6+

### 安装步骤

1. **克隆项目**
   ```bash
   git clone <repository-url>
   cd CodeRoulette-be
   ```

2. **配置环境变量**
   ```bash
   cp env.example .env
   # 编辑 .env 文件，配置数据库等连接信息
   ```

3. **启动依赖服务**
   ```bash
   # 启动数据库和消息队列
   docker-compose up -d postgres redis kafka
   ```

4. **数据库迁移**
   ```bash
   # 执行数据库迁移
   go run scripts/migrate.go up
   ```

5. **启动服务**
   ```bash
   # 方式1：启动所有服务
   go run main.go
   
   # 方式2：启动单个服务
   go run main.go user      # 用户服务
   go run main.go match     # 匹配服务
   go run main.go battle    # 对战服务
   go run main.go problem   # 题目服务
   go run main.go report    # 战报服务
   go run main.go spectator # 观战服务
   go run main.go gateway   # 网关服务
   
   # 方式3：使用Docker Compose启动所有服务
   docker-compose up --build
   ```

## 📝 开发指南

### 代码规范

- 遵循 Go 官方代码规范
- 使用 `gofmt` 格式化代码
- 添加必要的注释和文档

### 测试

```bash
# 运行单元测试
go test ./...

# 运行集成测试
go test -tags=integration ./...
```

### 构建

```bash
# 构建所有服务
make build

# 构建特定服务
go build -o bin/battle ./cmd/battle
```

## 🤝 贡献指南

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 创建 Pull Request

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

















重新深入检查后的准确实现情况报告
您说得对，我之前的评估确实有误。经过更仔细的层层检查，以下是真实的实现情况：
❌ 严重问题：大量功能未实际集成
1. 用户认证系统 - 🔴 未集成
✅ 用户服务代码完整（service, handler, repo）
❌ JWT认证完全未实现（pkg/auth/auth.go 只有占位符）
❌ 用户路由未注册到主程序（main.go中没有用户handler）
❌ 登录后无token返回（handler只返回用户信息）
2. 题目系统 - 🔴 未集成
✅ 题目服务代码完整
❌ 题目handler使用构建标签（//go:build problems）
❌ 题目服务未注册到主程序
❌ 题目路由完全不可用
3. 判题系统 - 🔴 未集成
✅ 判题服务代码完整
❌ 判题handler使用构建标签（//go:build judge）
❌ 判题服务未注册到主程序
❌ 代码提交功能不可用
4. 战报系统 - �� 未集成
✅ 战报服务代码完整
❌ 战报handler存在但未注册
❌ 战报服务未注册到主程序
❌ 战报功能完全不可用
5. WebSocket系统 - 🟡 部分实现
✅ WebSocket连接处理
❌ 房间管理未实现（只有单个连接处理）
❌ 广播机制未实现（注释掉的代码）
❌ 连接池管理缺失
✅ 实际可用的功能
1. 匹配系统 - 🟢 完整可用
✅ 匹配池管理
✅ 匹配引擎
✅ 匹配服务
✅ API路由已注册
2. 数据库层 - �� 完整可用
✅ 数据模型定义
✅ 数据库迁移
✅ 基础CRUD操作
3. 基础架构 - 🟢 完整可用
✅ 配置管理
✅ 数据库连接
✅ 基础路由框架
🚨 关键发现
主程序只注册了匹配功能：
大量服务使用构建标签：
//go:build problems - 题目功能
//go:build judge - 判题功能
这些功能在默认构建中完全不可用
用户认证严重缺失：
无JWT实现
无认证中间件
无路由保护
WebSocket功能不完整：
缺少房间管理
缺少广播机制
缺少连接池
📊 真实完成度评估
功能模块	代码完成度	集成状态	实际可用性
匹配系统	95%	✅ 已集成	✅ 可用
用户系统	80%	❌ 未集成	❌ 不可用
题目系统	90%	❌ 未集成	❌ 不可用
判题系统	85%	❌ 未集成	❌ 不可用
战报系统	90%	❌ 未集成	❌ 不可用
WebSocket	40%	�� 部分集成	�� 基础可用
认证系统	10%	❌ 未实现	❌ 不可用
�� 实际项目状态
当前状态： �� MVP原型阶段，仅匹配功能可用
可用的API端点：
GET /api/v1/health - 健康检查
POST /api/v1/matches/queue - 进入匹配队列
GET /api/v1/matches/status/:id - 获取匹配状态
GET /api/v1/matches/queue-status - 获取队列状态
GET /ws/match/:roomId - WebSocket连接（功能不完整）
缺失的关键功能：
用户注册/登录
题目管理
代码提交和判题
战报生成
认证和授权
完整的WebSocket功能