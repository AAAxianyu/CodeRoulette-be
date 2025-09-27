# CodeRoulette Backend - 项目总结

> CodeRoulette 是一个面向程序员的实时对战平台，支持匹配、解题、观战、战报分析等功能。本仓库为后端服务，采用 Go + Gin + PostgreSQL + Redis + Kafka + Docker 技术栈，实现可扩展的分布式后端。

## 🚀 功能特性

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
├── cmd/                    # 各个微服务入口
│   ├── battle/             # 对战服务
│   ├── gateway/            # 网关服务（API 聚合）
│   ├── match/              # 匹配服务
│   ├── problem/            # 题目服务
│   ├── report/             # 战报服务
│   ├── spectator/          # 观战服务
│   └── user/               # 用户服务
│
├── deployments/            # 部署相关
│   ├── configs/            # 配置文件
│   ├── docker/             # Dockerfile
│   └── k8s/                # K8s YAML
│
├── internal/               # 业务实现
│   ├── config/             # 配置管理
│   ├── database/           # 数据库初始化 & 迁移
│   ├── services/           # 各个核心业务模块
│   └── websocket/          # WebSocket 管理
├── pkg/                    # 公共工具包
│   ├── auth/               # JWT/OAuth
│   ├── middleware/         # 中间件
│   ├── utils/              # 工具函数
│   └── logger/             # 日志封装
├── scripts/                # 脚本
└── go.mod
```

## 🌐 API 路由

### 网关服务 (端口: 8080) - 统一入口

**所有API都通过网关服务统一访问，网关会自动代理到对应的微服务。**

#### 健康检查
- `GET /health` - 网关健康检查
- `GET /status` - 所有服务状态检查

#### 用户服务路由

- `POST /user/register` - 用户注册
  - **请求体**:
    ```json
    {
      "username": "string (3-20字符)",
      "email": "string (有效邮箱)",
      "password": "string (最少6字符)",
      "nickname": "string (1-50字符)"
    }
    ```
  - **响应**: 用户信息

- `POST /user/login` - 用户登录
  - **请求体**:
    ```json
    {
      "username": "string",
      "password": "string"
    }
    ```
  - **响应**: 用户信息和JWT token

- `GET /user/profile/:id` - 获取用户资料
  - **路径参数**: `id` - 用户ID
  - **响应**: 用户详细信息

- `PUT /user/profile/:id` - 更新用户资料 (需要认证)
  - **路径参数**: `id` - 用户ID
  - **请求体**:
    ```json
    {
      "nickname": "string (1-50字符, 可选)",
      "avatar": "string (URL, 可选)"
    }
    ```
  - **响应**: 更新后的用户信息

- `GET /user/rankings` - 获取排行榜
  - **查询参数**: `limit` - 返回数量 (默认10, 最大100)
  - **响应**: 用户排行榜列表

#### 匹配服务路由 (需要认证)

- `POST /match/join` - 加入匹配池
  - **请求体**:
    ```json
    {
      "difficulty": "integer (1-5)"
    }
    ```
  - **响应**: 匹配结果

- `DELETE /match/cancel` - 取消匹配
  - **响应**: 取消成功消息

- `POST /match/room/create` - 创建自定义房间
  - **请求体**:
    ```json
    {
      "difficulty": "integer (1-5)",
      "max_users": "integer (2-8)"
    }
    ```
  - **响应**: 房间信息

- `POST /match/room/join/:id` - 加入房间
  - **路径参数**: `id` - 房间ID
  - **响应**: 房间信息

#### 对战服务路由 (需要认证)

- `GET /battle/status/:id` - 获取对战状态
  - **路径参数**: `id` - 对战ID
  - **响应**: 对战详细信息

- `POST /battle/submit/:id` - 提交代码
  - **路径参数**: `id` - 对战ID
  - **请求体**:
    ```json
    {
      "code": "string (代码内容)",
      "language": "string (编程语言)"
    }
    ```
  - **响应**: 提交成功消息

- `POST /battle/skill/:id/use` - 使用技能卡
  - **路径参数**: `id` - 对战ID
  - **请求体**:
    ```json
    {
      "skill_card_id": "integer"
    }
    ```
  - **响应**: 使用成功消息

#### 题目服务路由

- `GET /problem/random` - 获取随机题目
  - **查询参数**: `difficulty` - 难度等级 (1-5, 可选)
  - **响应**: 题目信息

- `GET /problem/:id` - 获取题目详情
  - **路径参数**: `id` - 题目ID
  - **响应**: 题目详细信息

- `GET /problem/` - 获取题目列表
  - **查询参数**: 
    - `page` - 页码 (默认1)
    - `page_size` - 每页数量 (默认10, 最大100)
    - `difficulty` - 难度等级 (1-5, 可选)
  - **响应**: 题目列表和分页信息

- `POST /problem/create` - 创建题目 (需要认证)
  - **请求体**:
    ```json
    {
      "title": "string (1-200字符)",
      "description": "string",
      "difficulty": "integer (1-5)",
      "time_limit": "integer (毫秒, 最少1000)",
      "memory_limit": "integer (MB, 最少64)",
      "test_cases": [
        {
          "input": "string",
          "output": "string"
        }
      ],
      "solution": "string",
      "tags": ["string"]
    }
    ```
  - **响应**: 创建的题目信息

- `PUT /problem/:id` - 更新题目 (需要认证)
  - **路径参数**: `id` - 题目ID
  - **请求体**: 同创建题目
  - **响应**: 更新后的题目信息

- `DELETE /problem/:id` - 删除题目 (需要认证)
  - **路径参数**: `id` - 题目ID
  - **响应**: 删除成功消息

#### 战报服务路由

- `GET /report/battle/:id` - 获取战报
  - **路径参数**: `id` - 对战ID
  - **响应**: 战报详细信息

- `GET /report/battle/:id/replay` - 获取对战回放
  - **路径参数**: `id` - 对战ID
  - **响应**: 回放数据

- `GET /report/battle/:id/analysis` - 获取AI分析
  - **路径参数**: `id` - 对战ID
  - **响应**: AI分析结果

- `POST /report/battle/:id` - 创建战报 (需要认证)
  - **路径参数**: `id` - 对战ID
  - **请求体**:
    ```json
    {
      "title": "string (1-200字符)",
      "content": "string"
    }
    ```
  - **响应**: 创建的战报信息

#### 观战服务路由

- `GET /spectator/live/:id` - 加入观战频道 (WebSocket)
  - **路径参数**: `id` - 对战ID
  - **连接类型**: WebSocket
  - **消息格式**:
    ```json
    {
      "type": "ping|comment",
      "content": "string (评论内容)",
      "timestamp": "integer (时间戳)"
    }
    ```

- `POST /spectator/comment/:id` - 发送弹幕评论 (需要认证)
  - **路径参数**: `id` - 对战ID
  - **请求体**:
    ```json
    {
      "content": "string (1-200字符)",
      "timestamp": "integer (对战开始后的秒数)"
    }
    ```
  - **响应**: 评论信息

- `GET /spectator/comments/:id` - 获取评论列表
  - **路径参数**: `id` - 对战ID
  - **查询参数**: `limit` - 返回数量 (默认50, 最大100)
  - **响应**: 评论列表

---

### 微服务直接访问 (开发调试用)

### 用户服务 (端口: 8001)

#### 用户认证
- `POST /user/register` - 用户注册
  - **请求体**:
    ```json
    {
      "username": "string (3-20字符)",
      "email": "string (有效邮箱)",
      "password": "string (最少6字符)",
      "nickname": "string (1-50字符)"
    }
    ```
  - **响应**: 用户信息

- `POST /user/login` - 用户登录
  - **请求体**:
    ```json
    {
      "username": "string",
      "password": "string"
    }
    ```
  - **响应**: 用户信息和JWT token

#### 用户管理
- `GET /user/profile/:id` - 获取用户资料
  - **路径参数**: `id` - 用户ID
  - **响应**: 用户详细信息

- `PUT /user/profile/:id` - 更新用户资料 (需要认证)
  - **路径参数**: `id` - 用户ID
  - **请求体**:
    ```json
    {
      "nickname": "string (1-50字符, 可选)",
      "avatar": "string (URL, 可选)"
    }
    ```
  - **响应**: 更新后的用户信息

- `GET /user/rankings` - 获取排行榜
  - **查询参数**: `limit` - 返回数量 (默认10, 最大100)
  - **响应**: 用户排行榜列表

### 匹配服务 (端口: 8002)

所有匹配服务接口都需要JWT认证。

#### 匹配管理
- `POST /match/join` - 加入匹配池
  - **请求体**:
    ```json
    {
      "difficulty": "integer (1-5)"
    }
    ```
  - **响应**: 匹配结果

- `DELETE /match/cancel` - 取消匹配
  - **响应**: 取消成功消息

#### 房间管理
- `POST /match/room/create` - 创建自定义房间
  - **请求体**:
    ```json
    {
      "difficulty": "integer (1-5)",
      "max_users": "integer (2-8)"
    }
    ```
  - **响应**: 房间信息

- `POST /match/room/join/:id` - 加入房间
  - **路径参数**: `id` - 房间ID
  - **响应**: 房间信息

### 对战服务 (端口: 8003)

所有对战服务接口都需要JWT认证。

#### 对战管理
- `GET /battle/status/:id` - 获取对战状态
  - **路径参数**: `id` - 对战ID
  - **响应**: 对战详细信息

- `POST /battle/submit/:id` - 提交代码
  - **路径参数**: `id` - 对战ID
  - **请求体**:
    ```json
    {
      "code": "string (代码内容)",
      "language": "string (编程语言)"
    }
    ```
  - **响应**: 提交成功消息

- `POST /battle/skill/:id/use` - 使用技能卡
  - **路径参数**: `id` - 对战ID
  - **请求体**:
    ```json
    {
      "skill_card_id": "integer"
    }
    ```
  - **响应**: 使用成功消息

### 题目服务 (端口: 8004)

#### 题目管理
- `GET /problem/random` - 获取随机题目
  - **查询参数**: `difficulty` - 难度等级 (1-5, 可选)
  - **响应**: 题目信息

- `GET /problem/:id` - 获取题目详情
  - **路径参数**: `id` - 题目ID
  - **响应**: 题目详细信息

- `GET /problem/` - 获取题目列表
  - **查询参数**: 
    - `page` - 页码 (默认1)
    - `page_size` - 每页数量 (默认10, 最大100)
    - `difficulty` - 难度等级 (1-5, 可选)
  - **响应**: 题目列表和分页信息

#### 题目管理 (需要认证)
- `POST /problem/create` - 创建题目
  - **请求体**:
    ```json
    {
      "title": "string (1-200字符)",
      "description": "string",
      "difficulty": "integer (1-5)",
      "time_limit": "integer (毫秒, 最少1000)",
      "memory_limit": "integer (MB, 最少64)",
      "test_cases": [
        {
          "input": "string",
          "output": "string"
        }
      ],
      "solution": "string",
      "tags": ["string"]
    }
    ```
  - **响应**: 创建的题目信息

- `PUT /problem/:id` - 更新题目
  - **路径参数**: `id` - 题目ID
  - **请求体**: 同创建题目
  - **响应**: 更新后的题目信息

- `DELETE /problem/:id` - 删除题目
  - **路径参数**: `id` - 题目ID
  - **响应**: 删除成功消息

### 战报服务 (端口: 8005)

#### 战报管理
- `GET /report/battle/:id` - 获取战报
  - **路径参数**: `id` - 对战ID
  - **响应**: 战报详细信息

- `GET /report/battle/:id/replay` - 获取对战回放
  - **路径参数**: `id` - 对战ID
  - **响应**: 回放数据

- `GET /report/battle/:id/analysis` - 获取AI分析
  - **路径参数**: `id` - 对战ID
  - **响应**: AI分析结果

- `POST /report/battle/:id` - 创建战报 (需要认证)
  - **路径参数**: `id` - 对战ID
  - **请求体**:
    ```json
    {
      "title": "string (1-200字符)",
      "content": "string"
    }
    ```
  - **响应**: 创建的战报信息

### 观战服务 (端口: 8006)

#### 观战管理
- `GET /spectator/live/:id` - 加入观战频道 (WebSocket)
  - **路径参数**: `id` - 对战ID
  - **连接类型**: WebSocket
  - **消息格式**:
    ```json
    {
      "type": "ping|comment",
      "content": "string (评论内容)",
      "timestamp": "integer (时间戳)"
    }
    ```

- `POST /spectator/comment/:id` - 发送弹幕评论 (需要认证)
  - **路径参数**: `id` - 对战ID
  - **请求体**:
    ```json
    {
      "content": "string (1-200字符)",
      "timestamp": "integer (对战开始后的秒数)"
    }
    ```
  - **响应**: 评论信息

- `GET /spectator/comments/:id` - 获取评论列表
  - **路径参数**: `id` - 对战ID
  - **查询参数**: `limit` - 返回数量 (默认50, 最大100)
  - **响应**: 评论列表

## 🔧 核心功能

### 1. 用户系统
- 用户注册/登录 (JWT 认证)
- 用户资料管理
- 排行榜系统
- 密码加密存储 (Argon2)

### 2. 匹配系统
- 智能匹配算法
- 自定义房间
- 技能卡机制
- 实时匹配状态

### 3. 对战系统
- 代码提交与判题
- 实时状态同步
- 技能卡使用
- 胜负判定

### 4. 题目系统
- 题目 CRUD 操作
- 随机出题
- 难度分级
- 测试用例管理

### 5. 战报系统
- 战报存储
- AI 分析
- 对战回放
- 时间线事件

### 6. 观战系统
- WebSocket 实时观战
- 弹幕评论
- 实时状态推送

## 🛠️ 开发工具

### Makefile 命令
```bash
make build        # 构建所有服务
make run          # 运行所有服务
make test         # 运行测试
make clean        # 清理构建文件
make docker-build # 构建Docker镜像
make docker-run   # 使用Docker Compose运行
make migrate      # 执行数据库迁移
make seed         # 初始化题目数据
```

### 数据库迁移
```bash
# 执行迁移
./scripts/migrate.sh up

# 回滚迁移
./scripts/migrate.sh down

# 查看状态
./scripts/migrate.sh status
```

### 初始化数据
```bash
# 初始化题目数据
go run scripts/seed_problems.go
```

## 🔒 安全特性

- JWT 认证与授权
- 密码 Argon2 加密
- 请求限流
- CORS 支持
- 输入验证
- SQL 注入防护

## 📈 性能优化

- 数据库连接池
- Redis 缓存
- 异步消息处理
- 代码沙盒隔离
- 负载均衡

## 🚀 部署方案

### 本地开发
```bash
# 1. 克隆项目
git clone <repository-url>
cd CodeRoulette-be

# 2. 安装依赖
go mod tidy

# 3. 配置数据库
# 修改 deployments/configs/config.yaml 中的数据库配置

# 4. 启动服务
# Windows
scripts/start.bat

# Linux/Mac
chmod +x scripts/start.sh
./scripts/start.sh
```

### Docker 部署
```bash
# 使用 Docker Compose
docker-compose up -d
```

### Kubernetes 部署
```bash
# 部署到 K8s
kubectl apply -f deployments/k8s/
```

## 📊 服务端口

| 服务 | 端口 | 描述 | 状态 |
|------|------|------|------|
| **Gateway** | **8080** | **API网关，统一入口** | ✅ **推荐使用** |
| User | 8001 | 用户服务 | 🔧 开发调试用 |
| Match | 8002 | 匹配服务 | 🔧 开发调试用 |
| Battle | 8003 | 对战服务 | 🔧 开发调试用 |
| Problem | 8004 | 题目服务 | 🔧 开发调试用 |
| Report | 8005 | 战报服务 | 🔧 开发调试用 |
| Spectator | 8006 | 观战服务 | 🔧 开发调试用 |
| Judge | 8007 | 判题服务 | 🔧 开发调试用 |

> **注意**: 生产环境建议只通过网关服务 (8080端口) 访问所有API，微服务直接访问仅用于开发调试。

## 🔄 数据流

1. **用户注册/登录** → 用户服务 → JWT Token
2. **匹配请求** → 匹配服务 → 匹配引擎 → 创建对战
3. **代码提交** → 对战服务 → 判题服务 → 结果更新
4. **观战** → 观战服务 → WebSocket → 实时推送
5. **战报生成** → 战报服务 → AI分析 → 存储

## 🎯 技术栈

- **后端框架**: Go + Gin
- **数据库**: PostgreSQL
- **缓存**: Redis
- **消息队列**: Kafka
- **容器化**: Docker
- **认证**: JWT
- **实时通信**: WebSocket
- **代码执行**: Docker沙盒
- **监控**: Prometheus
- **日志**: Zap

## 📝 响应格式

所有API响应都遵循统一格式：

```json
{
  "code": 0,           // 状态码，0表示成功
  "message": "success", // 消息
  "data": {}           // 数据内容
}
```

错误响应：
```json
{
  "code": 400,         // HTTP状态码
  "message": "错误信息"
}
```

## 🚀 使用说明

1. **启动服务**: `go run main.go` 或 `docker-compose up -d`
2. **访问API**: 通过 **http://localhost:8080** 访问所有API (推荐)
3. **认证方式**: 在请求头中添加 `Authorization: Bearer <JWT_TOKEN>`
4. **WebSocket**: 通过 `ws://localhost:8080/spectator/live/:id` 连接观战频道
5. **健康检查**: 访问 `http://localhost:8080/health` 检查网关状态
6. **服务状态**: 访问 `http://localhost:8080/status` 查看所有微服务状态

> **重要**: 所有API请求都应该通过网关服务 (8080端口) 进行，网关会自动代理到对应的微服务。

## 🔐 认证说明

- 需要认证的接口在请求头中添加：`Authorization: Bearer <JWT_TOKEN>`
- JWT Token在用户登录后获得
- Token有效期：24小时
- 支持Token刷新

## 🌟 特色功能

1. **智能匹配算法**：根据用户技能等级和难度偏好进行匹配
2. **实时对战**：WebSocket实时同步对战状态
3. **代码沙盒**：Docker容器安全执行用户代码
4. **技能卡系统**：增加对战策略性和趣味性
5. **观战系统**：支持实时观战和弹幕互动
6. **AI分析**：对战结束后提供智能分析报告
7. **微服务架构**：高可扩展性和可维护性