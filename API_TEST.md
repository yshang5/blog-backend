# API 测试文档

## 基础地址
```
http://localhost:8080/api/v1
```

---

## 1. 用户认证

### 1.1 注册
```bash
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "ldd",
    "password": "sly220620",
    "email": "ldd@example.com"
  }'
```

**响应：**
```json
{
  "code": 200,
  "msg": "注册成功",
  "data": null
}
```

---

### 1.2 登录
```bash
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "ldd",
    "password": "sly220620"
  }'
```

**响应：**
```json
{
  "code": 200,
  "msg": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

**记住这个token，后面需要用！**

---

## 2. 文章管理

### 2.1 创建文章（需要认证）
```bash
# 替换 YOUR_TOKEN_HERE 为登录返回的token
curl -X POST http://localhost:8080/api/v1/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -d '{
    "title": "我的第一篇文章",
    "content": "这是文章的内容，可以很长很长..."
  }'
```

**响应：**
```json
{
  "code": 200,
  "msg": "文章创建成功",
  "data": null
}
```

---

### 2.2 获取文章列表（公开）
```bash
# 不需要token
curl -X GET "http://localhost:8080/api/v1/posts?page=1&page_size=10"
```

**响应：**
```json
{
  "code": 200,
  "msg": "success",
  "data": {
    "list": [
      {
        "ID": 1,
        "CreatedAt": "2024-11-23T10:00:00Z",
        "UpdatedAt": "2024-11-23T10:00:00Z",
        "DeletedAt": null,
        "title": "我的第一篇文章",
        "content": "这是文章的内容...",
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

### 2.3 获取文章详情（公开）
```bash
# 不需要token
curl -X GET http://localhost:8080/api/v1/posts/1
```

**响应：**
```json
{
  "code": 200,
  "msg": "success",
  "data": {
    "ID": 1,
    "title": "我的第一篇文章",
    "content": "这是文章的内容...",
    "user_id": 1,
    "CreatedAt": "2024-11-23T10:00:00Z"
  }
}
```

---

### 2.4 更新文章（需要认证+作者）
```bash
# 只有文章作者才能更新
curl -X PUT http://localhost:8080/api/v1/posts/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -d '{
    "title": "修改后的标题",
    "content": "修改后的内容"
  }'
```

**响应：**
```json
{
  "code": 200,
  "msg": "文章更新成功",
  "data": null
}
```

---

### 2.5 删除文章（需要认证+作者）
```bash
# 只有文章作者才能删除
curl -X DELETE http://localhost:8080/api/v1/posts/1 \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

**响应：**
```json
{
  "code": 200,
  "msg": "文章删除成功",
  "data": null
}
```

---

## 3. 评论管理

### 3.1 发表评论（需要认证）
```bash
# 替换 YOUR_TOKEN_HERE 为登录返回的token
curl -X POST http://localhost:8080/api/v1/comments \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -d '{
    "content": "这是一条评论",
    "post_id": 1
  }'
```

**响应：**
```json
{
  "code": 200,
  "msg": "评论发表成功",
  "data": null
}
```

---

### 3.2 获取文章的评论列表（公开）
```bash
# 不需要token
curl -X GET http://localhost:8080/api/v1/posts/1/comments
```

**响应：**
```json
{
  "code": 200,
  "msg": "success",
  "data": {
    "comments": [
      {
        "ID": 1,
        "CreatedAt": "2024-11-23T10:00:00Z",
        "UpdatedAt": "2024-11-23T10:00:00Z",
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

## 完整测试流程

### 步骤1：启动服务器
```bash
cd /Users/yueshang/GolandProjects/blog-backend
go run cmd/blog/main.go
```

### 步骤2：注册用户
```bash
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{"username": "ldd", "password": "sly220620", "email": "ldd@example.com"}'
```

### 步骤3：登录获取Token
```bash
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"username": "ldd", "password": "sly220620"}'
```

### 步骤4：创建文章（用上面得到的token）
```bash
TOKEN="eyJhbGc..."  # 替换为真实token

curl -X POST http://localhost:8080/api/v1/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"title": "测试文章", "content": "这是测试内容"}'
```

### 步骤5：查看文章列表
```bash
curl -X GET http://localhost:8080/api/v1/posts
```

### 步骤6：发表评论
```bash
TOKEN="eyJhbGc..."  # 替换为真实token

curl -X POST http://localhost:8080/api/v1/comments \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"content": "很棒的文章！", "post_id": 1}'
```

### 步骤7：查看文章评论
```bash
curl -X GET http://localhost:8080/api/v1/posts/1/comments
```

---

## 错误响应示例

### 未登录
```json
{
  "code": 401,
  "msg": "请先登录",
  "data": null
}
```

### 无权操作
```json
{
  "code": 400,
  "msg": "无权修改此文章",
  "data": null
}
```

### 文章不存在
```json
{
  "code": 400,
  "msg": "文章不存在",
  "data": null
}
```

