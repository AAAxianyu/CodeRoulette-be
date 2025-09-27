# CodeRoulette-be 项目从零搭建详细流程

## 1. 项目初始化

### 1.1 创建项目目录结构
- 建议先规划好整体目录结构，参考当前项目：
  - `cmd/`：各微服务入口（main.go）
  - `internal/`：核心业务逻辑（config、database、services）
  - `pkg/`：通用工具和中间件
  - `deployments/`：配置与部署相关文件
  - `scripts/`：数据库迁移、初始化脚本
  - `bin/`：编译后的二进制文件
  - `init.sql/`：数据库初始化 SQL

### 1.2 初始化 go.mod
- 在项目根目录执行 `go mod init <module-name>`，生成 `go.mod` 和 `go.sum`。

---

## 2. 配置管理

### 2.1 设计配置文件
- 在 `deployments/configs/config.yaml` 设计全局配置（如数据库、Redis、服务端口等）。
- 在 `internal/config/config.go` 编写配置加载逻辑，解析 `config.yaml`。

---

## 3. 数据库设计与初始化

### 3.1 设计数据模型
- 在 `internal/database/models.go` 定义所有核心实体（如 User、Problem、Match 等）。
- 建议先画 ER 图，确定表结构和字段。

### 3.2 数据库连接与操作
- 在 `internal/database/database.go` 实现数据库连接、基础操作（如 InitDB、CloseDB）。
- 在 `scripts/migrate.go` 编写数据库迁移脚本，自动建表。

### 3.3 初始化 SQL
- 在 `init.sql/` 编写初始化 SQL，包含建表、初始数据。

---

## 4. 领域服务设计

### 4.1 领域模型与 Service 层
- 在 `internal/services/{service}/service.go` 设计领域服务（如 UserService、MatchService），实现核心业务逻辑。
- 领域模型优先，先定义结构体和方法。

### 4.2 Repository 层
- 在 `internal/database/` 或各 service 下实现 repo 层，负责数据持久化。
- 例如 `internal/services/user/service.go` 可调用 `internal/database/database.go` 的方法。

---

## 5. Handler 层设计

### 5.1 路由与请求处理
- 在 `internal/services/{service}/handler.go` 设计 HTTP 路由和请求处理函数。
- 负责参数校验、调用 service 层、返回响应。

### 5.2 DTO 设计
- 在 handler 层或单独的 dto.go 文件定义 DTO，用于请求和响应的数据结构。

---

## 6. 中间件与工具

### 6.1 认证、日志、限流等
- 在 `pkg/middleware/` 设计认证（auth.go）、日志（logger.go）、限流（ratelimit.go）、CORS（cors.go）等中间件。
- 在 `pkg/utils/` 实现通用工具函数（如密码加密、统一响应格式）。

---

## 7. 微服务入口与启动

### 7.1 各服务入口
- 在 `cmd/{service}/main.go` 编写服务启动入口，加载配置、初始化数据库、注册路由和中间件，启动 HTTP 服务。

### 7.2 网关设计
- 在 `cmd/gateway/main.go` 和 `internal/services/gateway/` 设计网关服务，统一入口、路由转发、认证鉴权。

---

## 8. 服务间交互

### 8.1 API 设计
- 各服务通过 HTTP/gRPC API 交互，接口协议在 handler/service 层定义。
- 服务地址和端口在 `config.yaml` 配置。

### 8.2 服务注册与发现
- 本地开发用静态配置，生产环境用 K8s 配置（`deployments/k8s/`）。
- 服务注册、发现、负载均衡由 K8s 或 Consul 管理。

---

## 9. 部署与运维

### 9.1 Docker 化
- 编写 `Dockerfile`、`Dockerfile.cn`，为每个服务构建镜像。
- 在 `docker-compose.yml` 编排多服务本地运行。

### 9.2 K8s 部署
- 在 `deployments/k8s/` 编写各服务的部署、ConfigMap、Namespace、数据库、Redis 等 YAML 文件。

### 9.3 启动脚本
- 在 `scripts/start.sh`、`scripts/start.bat` 编写一键启动脚本。

---

## 10. 设计顺序建议

1. 规划目录结构，初始化 go.mod
2. 设计配置文件和加载逻辑
3. 设计数据库模型和初始化脚本
4. 编写数据库连接和迁移代码
5. 设计领域模型和 service 层
6. 实现 repo 层
7. 设计 handler 层和 DTO
8. 编写中间件和工具
9. 实现各服务入口 main.go
10. 设计网关服务
11. 实现服务间 API 交互
12. 编写 Docker、K8s 部署文件
13. 编写启动脚本

---

# 文件分工一览表

| 步骤 | 文件/目录 | 主要内容 |
|------|-----------|----------|
| 项目初始化 | go.mod, go.sum | Go 项目依赖管理 |
| 配置管理 | deployments/configs/config.yaml, internal/config/config.go | 全局配置与加载 |
| 数据库设计 | internal/database/models.go, init.sql/, scripts/migrate.go | 数据模型、初始化、迁移 |
| 领域服务 | internal/services/{service}/service.go | 业务逻辑 |
| Repository | internal/database/database.go | 数据持久化 |
| Handler | internal/services/{service}/handler.go | 路由与请求处理 |
| DTO | handler.go 或 dto.go | 请求/响应结构体 |
| 中间件 | pkg/middleware/ | 认证、日志、限流等 |
| 工具 | pkg/utils/ | 通用工具函数 |
| 服务入口 | cmd/{service}/main.go | 服务启动入口 |
| 网关 | cmd/gateway/main.go, internal/services/gateway/ | 统一入口 |
| 服务交互 | handler.go, service.go | API 设计 |
| 部署 | Dockerfile, docker-compose.yml, deployments/k8s/ | 容器化与编排 |
| 启动脚本 | scripts/start.sh, scripts/start.bat | 一键启动 |

---

如需更细致的代码示例或流程图，可进一步补充。
