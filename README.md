# Blog Backend - 个人博客系统后端API

基于Go + Gin + GORM开发的博客系统后端，支持用户认证、文章管理、评论功能。

## 🚀 快速开始

```bash
# 1. 安装依赖
go mod tidy

# 2. 配置数据库（修改 configs/config.yaml）
# 3. 创建数据库
mysql -u root -p
CREATE DATABASE blog_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

# 4. 运行项目
go run cmd/blog/main.go
```

服务器启动在 `http://localhost:8080`

---

## 📖 API接口文档

### 基础地址
```
http://localhost:8080/api/v1
```

### ⚠️ 重要说明
- **查询类接口使用 GET 请求**（获取文章、获取评论等）
- **操作类接口使用 POST 请求**（注册、登录、创建、更新、删除等）
- **参数传递方式：**
  - 查询参数（如ID、分页）：放在 **URL参数（Query Parameter）** 中，如 `?id=1&page=1`
  - 业务数据（如标题、内容）：放在 **请求体（Body）** 中，JSON格式
  - Token认证：放在 **请求头（Header）** 中，`Authorization: Bearer {token}`

---

## 📋 接口总览

| 接口名称 | 请求方式 | 路径 | 是否需要认证 |
|---------|---------|------|-------------|
| 用户注册 | POST | `/register` | ❌ |
| 用户登录 | POST | `/login` | ❌ |
| 获取文章列表 | GET | `/posts/list` | ❌ |
| 获取文章详情 | GET | `/posts/detail` | ❌ |
| 创建文章 | POST | `/posts/create` | 🔒 需要 |
| 更新文章 | POST | `/posts/update` | 🔒 需要 |
| 删除文章 | POST | `/posts/delete` | 🔒 需要 |
| 发表评论 | POST | `/comments/create` | 🔒 需要 |
| 获取评论列表 | GET | `/comments/list` | ❌ |

---

## 1. 用户认证

### 1.1 用户注册

**接口：** `POST /api/v1/register`

**请求参数（Body）：**
```json
{
  "username": "ldd",           // 必填，用户名
  "password": "sly220620",     // 必填，密码（最少6位）
  "email": "ldd@example.com"   // 必填，邮箱格式
}
```

**测试命令：**
```bash
curl -X POST "http://localhost:8080/api/v1/register" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "ldd",
    "password": "sly220620",
    "email": "ldd@example.com"
  }'
```

**成功响应：**
```json
{
  "code": 200,
  "msg": "注册成功",
  "data": null
}
```

---

### 1.2 用户登录

**接口：** `POST /api/v1/login`

**请求参数（Body）：**
```json
{
  "username": "ldd",
  "password": "sly220620"
}
```

**测试命令：**
```bash
curl -X POST "http://localhost:8080/api/v1/login" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "ldd",
    "password": "sly220620"
  }'
```

**成功响应：**
```json
{
  "code": 200,
  "msg": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

> 💡 **重要：** 登录成功后，保存返回的 `token`，后续需要认证的接口都要在请求头中添加：
> ```
> Authorization: Bearer {token}
> ```

---

## 2. 文章管理

### 2.1 获取文章列表

**接口：** `GET /api/v1/posts/list`

**URL参数：**
- `page`：页码（可选，默认1）
- `page_size`：每页数量（可选，默认10，最大100）

**测试命令：**
```bash
# 获取第1页，每页10条
curl "http://localhost:8080/api/v1/posts/list?page=1&page_size=10"

# 或者浏览器直接访问
http://localhost:8080/api/v1/posts/list?page=1&page_size=10
```

**成功响应：**
```json
{
  "code": 200,
  "msg": "success",
  "data": {
    "list": [
      {
        "ID": 1,
        "CreatedAt": "2024-01-01T10:00:00Z",
        "UpdatedAt": "2024-01-01T10:00:00Z",
        "DeletedAt": null,
        "title": "我的第一篇博客",
        "content": "这是博客内容...",
        "user_id": 1
      }
    ],
    "total": 1,
    "page": 1,
    "page_size": 10
  }
}
```

---

### 2.2 获取文章详情

**接口：** `GET /api/v1/posts/detail`

**URL参数：**
- `id`：文章ID（必填）

**测试命令：**
```bash
curl "http://localhost:8080/api/v1/posts/detail?id=1"

# 或者浏览器直接访问
http://localhost:8080/api/v1/posts/detail?id=1
```

**成功响应：**
```json
{
  "code": 200,
  "msg": "success",
  "data": {
    "ID": 1,
    "CreatedAt": "2024-01-01T10:00:00Z",
    "UpdatedAt": "2024-01-01T10:00:00Z",
    "DeletedAt": null,
    "title": "我的第一篇博客",
    "content": "这是博客的完整内容...",
    "user_id": 1
  }
}
```

---

### 2.3 创建文章 🔒

**接口：** `POST /api/v1/posts/create`

**需要认证：** 是

**请求参数（Body）：**
```json
{
  "title": "我的新文章",
  "content": "这是文章的内容..."
}
```

**测试命令：**
```bash
# 替换 YOUR_TOKEN 为登录后获得的token
curl -X POST "http://localhost:8080/api/v1/posts/create" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "title": "我的新文章",
    "content": "这是文章的内容..."
  }'
```

**成功响应：**
```json
{
  "code": 200,
  "msg": "文章创建成功",
  "data": null
}
```

---

### 2.4 更新文章 🔒

**接口：** `POST /api/v1/posts/update`

**需要认证：** 是（只能更新自己的文章）

**URL参数：**
- `id`：文章ID（必填）

**请求参数（Body）：**
```json
{
  "title": "更新后的标题",
  "content": "更新后的内容..."
}
```

**测试命令：**
```bash
curl -X POST "http://localhost:8080/api/v1/posts/update?id=1" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "title": "更新后的标题",
    "content": "更新后的内容..."
  }'
```

**成功响应：**
```json
{
  "code": 200,
  "msg": "文章更新成功",
  "data": null
}
```

---

### 2.5 删除文章 🔒

**接口：** `POST /api/v1/posts/delete`

**需要认证：** 是（只能删除自己的文章）

**URL参数：**
- `id`：文章ID（必填）

**测试命令：**
```bash
curl -X POST "http://localhost:8080/api/v1/posts/delete?id=1" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

**成功响应：**
```json
{
  "code": 200,
  "msg": "文章删除成功",
  "data": null
}
```

---

## 3. 评论管理

### 3.1 发表评论 🔒

**接口：** `POST /api/v1/comments/create`

**需要认证：** 是

**请求参数（Body）：**
```json
{
  "content": "这是我的评论内容",
  "post_id": 1
}
```

**测试命令：**
```bash
curl -X POST "http://localhost:8080/api/v1/comments/create" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "content": "这是我的评论内容",
    "post_id": 1
  }'
```

**成功响应：**
```json
{
  "code": 200,
  "msg": "评论发表成功",
  "data": null
}
```

---

### 3.2 获取文章的评论列表

**接口：** `GET /api/v1/comments/list`

**URL参数：**
- `post_id`：文章ID（必填）

**测试命令：**
```bash
curl "http://localhost:8080/api/v1/comments/list?post_id=1"

# 或者浏览器直接访问
http://localhost:8080/api/v1/comments/list?post_id=1
```

**成功响应：**
```json
{
  "code": 200,
  "msg": "success",
  "data": {
    "comments": [
      {
        "ID": 1,
        "CreatedAt": "2024-01-01T10:00:00Z",
        "UpdatedAt": "2024-01-01T10:00:00Z",
        "DeletedAt": null,
        "content": "这是一条评论",
        "user_id": 1,
        "post_id": 1
      }
    ],
    "total": 1
  }
}
```

---

## 🧪 完整测试流程

### 步骤1：注册用户
```bash
curl -X POST "http://localhost:8080/api/v1/register" \
  -H "Content-Type: application/json" \
  -d '{"username":"ldd","password":"sly220620","email":"ldd@example.com"}'
```

### 步骤2：登录获取Token
```bash
curl -X POST "http://localhost:8080/api/v1/login" \
  -H "Content-Type: application/json" \
  -d '{"username":"ldd","password":"sly220620"}'
```

保存返回的token，例如：
```bash
export TOKEN="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

### 步骤3：创建文章
```bash
curl -X POST "http://localhost:8080/api/v1/posts/create" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"title":"我的第一篇文章","content":"这是文章内容"}'
```

### 步骤4：查看文章列表
```bash
curl "http://localhost:8080/api/v1/posts/list?page=1&page_size=10"
```

### 步骤5：查看文章详情
```bash
curl "http://localhost:8080/api/v1/posts/detail?id=1"
```

### 步骤6：发表评论
```bash
curl -X POST "http://localhost:8080/api/v1/comments/create" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"content":"这是一条评论","post_id":1}'
```

### 步骤7：查看评论列表
```bash
curl "http://localhost:8080/api/v1/comments/list?post_id=1"
```

### 步骤8：更新文章
```bash
curl -X POST "http://localhost:8080/api/v1/posts/update?id=1" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"title":"更新后的标题","content":"更新后的内容"}'
```

### 步骤9：删除文章
```bash
curl -X POST "http://localhost:8080/api/v1/posts/delete?id=1" \
  -H "Authorization: Bearer $TOKEN"
```

---

## ⚙️ 技术栈

- **语言：** Go 1.23
- **Web框架：** Gin
- **ORM：** GORM
- **数据库：** MySQL
- **认证：** JWT
- **密码加密：** bcrypt
- **配置管理：** Viper

---

## ❌ 常见错误

### 1. Token相关
```json
{
  "code": 401,
  "msg": "请先登录",
  "data": null
}
```
**解决：** 确保在请求头中添加了正确的 `Authorization: Bearer {token}`

### 2. 权限不足
```json
{
  "code": 400,
  "msg": "无权限修改此文章",
  "data": null
}
```
**解决：** 只能修改/删除自己创建的文章

### 3. 参数错误
```json
{
  "code": 400,
  "msg": "参数错误：...",
  "data": null
}
```
**解决：** 检查请求参数是否完整且格式正确

---

## 📝 项目结构

```
blog-backend/
├── api/v1/                # API层
│   ├── handlers/          # 请求处理器
│   ├── middleware/        # 中间件
│   └── routes/            # 路由配置
├── cmd/blog/              # 程序入口
├── configs/               # 配置文件
├── internal/              # 内部包
│   ├── models/            # 数据模型
│   ├── repository/        # 数据访问层
│   └── services/          # 业务逻辑层
└── pkg/                   # 公共工具包
    ├── database/          # 数据库连接
    ├── jwt/               # JWT工具
    └── response/          # 统一响应
```

---
