# 项目目录结构说明

## 📁 目录结构
```
blog-backend/
├── cmd/                        # 应用程序入口目录
│   └── blog/                   # 主应用程序
│       └── main.go            # 程序入口文件（类似Java的main方法所在类）
│
├── api/                        # API层（对外接口层）
│   └── v1/                    # API版本v1
│       ├── handlers/          # 处理器/控制器（类似Java的Controller）
│       │   ├── user_handler.go      # 用户相关接口
│       │   ├── post_handler.go      # 文章相关接口
│       │   └── comment_handler.go   # 评论相关接口
│       ├── middleware/        # 中间件（类似Java的Interceptor/Filter）
│       │   ├── auth.go             # JWT认证中间件
│       │   ├── cors.go             # 跨域处理
│       │   └── logger.go           # 日志中间件
│       └── routes/            # 路由配置（类似Java的路由映射）
│           └── routes.go           # 路由注册
│
├── internal/                   # 私有应用代码（不能被外部导入）
│   ├── models/                # 数据模型（类似Java的Entity/Model）
│   │   ├── user.go                # 用户模型
│   │   ├── post.go                # 文章模型
│   │   └── comment.go             # 评论模型
│   ├── services/              # 业务逻辑层（类似Java的Service）
│   │   ├── user_service.go        # 用户业务逻辑
│   │   ├── post_service.go        # 文章业务逻辑
│   │   └── comment_service.go     # 评论业务逻辑
│   └── repository/            # 数据访问层（类似Java的DAO/Repository）
│       ├── user_repository.go     # 用户数据访问
│       ├── post_repository.go     # 文章数据访问
│       └── comment_repository.go  # 评论数据访问
│
├── pkg/                        # 可复用的公共包（可以被外部项目导入）
│   ├── database/              # 数据库相关
│   │   └── mysql.go              # 数据库连接初始化
│   ├── jwt/                   # JWT工具
│   │   └── jwt.go                # JWT生成和验证
│   ├── logger/                # 日志工具
│   │   └── logger.go             # 日志配置
│   └── response/              # 统一响应格式
│       └── response.go           # 响应结构体定义
│
├── configs/                    # 配置文件目录
│   ├── config.yaml            # 应用配置（数据库、服务器等）
│   └── config.go              # 配置加载代码
│
├── docs/                       # 文档目录
│   └── api.md                 # API接口文档
│
├── scripts/                    # 脚本目录
│   └── init_db.sql            # 数据库初始化脚本
│
├── .gitignore                 # Git忽略文件
├── go.mod                     # Go模块依赖文件（类似Java的pom.xml）
├── go.sum                     # 依赖版本锁定文件（类似Java的pom.xml.lock）
└── README.md                  # 项目说明文档
```

## 📖 目录职责详解

### 1️⃣ **cmd/** - 应用程序入口
- **Java对比**：类似于Spring Boot的`Application.java`主类
- **作用**：存放项目的可执行程序入口
- **说明**：每个子目录代表一个可执行程序，项目可能有多个入口（如主程序、定时任务等）

### 2️⃣ **api/v1/** - API接口层
这是MVC中的**Controller层**

#### **handlers/** - 处理器
- **Java对比**：相当于`@RestController`注解的类
- **职责**：
  - 接收HTTP请求
  - 参数验证和绑定
  - 调用Service层处理业务
  - 返回HTTP响应
- **示例**：处理`POST /api/v1/posts`创建文章的请求

#### **middleware/** - 中间件
- **Java对比**：类似于`HandlerInterceptor`或`Filter`
- **职责**：
  - 请求预处理（如JWT验证）
  - 日志记录
  - 跨域处理
  - 异常捕获
- **执行时机**：在请求到达handler之前或之后执行

#### **routes/** - 路由配置
- **Java对比**：类似于`@RequestMapping`的集中配置
- **职责**：定义URL路径与handler的映射关系

### 3️⃣ **internal/** - 核心业务代码

#### **models/** - 数据模型
- **Java对比**：相当于JPA的`@Entity`实体类
- **职责**：
  - 定义数据库表结构
  - GORM模型映射
  - 数据验证规则
- **示例**：`User`结构体对应`users`表

#### **services/** - 业务逻辑层
- **Java对比**：相当于`@Service`注解的类
- **职责**：
  - 核心业务逻辑处理
  - 数据转换和计算
  - 调用repository操作数据
  - 事务管理
- **示例**：验证文章作者权限、密码加密等

#### **repository/** - 数据访问层
- **Java对比**：相当于`@Repository`或DAO类
- **职责**：
  - 直接与数据库交互
  - CRUD操作封装
  - 复杂查询实现
- **示例**：`FindUserByUsername()`、`CreatePost()`

### 4️⃣ **pkg/** - 公共工具包
- **Java对比**：类似于`utils`或`common`包
- **特点**：这些代码可以被其他项目引用
- **内容**：
  - **database/**：数据库连接初始化
  - **jwt/**：JWT生成和验证工具
  - **logger/**：日志配置（如zap、logrus）
  - **response/**：统一API响应格式

### 5️⃣ **configs/** - 配置管理
- **Java对比**：类似于`application.yml`或`application.properties`
- **作用**：存放各种配置文件和配置加载代码
- **内容**：数据库连接、服务器端口、JWT密钥等

### 6️⃣ **docs/** - 文档
- API接口文档
- 开发指南
- 部署说明

### 7️⃣ **scripts/** - 脚本
- 数据库迁移脚本
- 部署脚本
- 数据初始化脚本

## 🔄 请求处理流程

以"创建文章"为例，对比Java：

```
请求流程：
HTTP请求 
  ↓
[middleware] 认证中间件（验证JWT）
  ↓
[routes] 路由匹配 → /api/v1/posts
  ↓
[handlers] post_handler.CreatePost()        ← Controller层
  ↓
[services] post_service.Create()            ← Service层
  ↓
[repository] post_repository.Create()       ← DAO层
  ↓
[models] Post结构体 → GORM → 数据库          ← Entity层
  ↓
返回响应
```

**Java对比：**
```
@RestController → @Service → @Repository → @Entity → Database
    ↑              ↑            ↑            ↑
 Handler      Service     Repository     Model
```

## 💡 Go vs Java 架构对比

| Go目录结构 | Java Spring Boot | 作用 |
|-----------|------------------|------|
| `cmd/blog/main.go` | `Application.java` | 程序入口 |
| `api/v1/handlers/` | `@RestController` | 控制器层 |
| `internal/services/` | `@Service` | 业务逻辑层 |
| `internal/repository/` | `@Repository` | 数据访问层 |
| `internal/models/` | `@Entity` | 数据模型 |
| `api/v1/middleware/` | `Interceptor/Filter` | 拦截器 |
| `pkg/` | `utils/common` | 工具类 |
| `configs/` | `application.yml` | 配置文件 |

## 🎯 关键理解点

1. **internal/** vs **pkg/**
   - `internal/`：项目私有代码，Go编译器会阻止外部导入
   - `pkg/`：可复用代码，可以被其他项目导入

2. **为什么要分层？**
   - 和Java一样，遵循"单一职责原则"
   - Handler只负责HTTP处理
   - Service专注业务逻辑
   - Repository只做数据访问
   - 便于测试和维护

3. **文件命名规范**
   - 全小写，用下划线分隔：`user_handler.go`
   - 包名与目录名一致：`package handlers`

现在目录结构已经创建好了，下一步我们可以：
1. 初始化Go模块（`go mod init`）
2. 创建基础配置文件
3. 编写main.go入口文件

你想先做哪一步？😊

