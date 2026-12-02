# ginskiff-admin

后台管理 API。基于 Gin、GORM，模块路径 `github.com/xing-zr/ginskiff`。

配套前端在同级目录 `ginskiff-admin-web`。

## 功能

- 登录：图形验证码、JWT access / refresh、登录失败锁定
- RBAC：用户、角色、菜单、部门、权限、接口映射
- 日志：登录日志、操作日志、运行时日志
- 统一返回 `{code, message, data, trace_id}`，`code === 0` 为成功

## 环境

Go 1.26+、MySQL 或 PostgreSQL、Redis。

## 启动

```bash
go mod tidy
cp config_example.yaml config.yaml
```

改 `config.yaml`：

- `path.root_path`：本仓库绝对路径
- `db`：库名、账号、密码。`prefix` 留空，表名不加前缀
- `redis`、`jwt.secret`

然后：

```bash
go run . migrate
go run . seed AdminSeed
go run .
```

默认端口 `9801`。健康检查：`GET /healthz`。

`seed` 的参数是填充方法名，`all` 执行全部。`AdminSeed` 会同步权限和接口映射；没有 `admin` 账号时创建它，默认密码 `admin123`。

`config.yaml` 不提交，配置项见 `config_example.yaml`。

不会迁移业务库里已有的 `users` 表，后台账号用 `admin_user`。

## 接口

| 前缀 | 说明 |
| --- | --- |
| `/api/auth/*` | 验证码、登录、刷新、登出、改密、当前用户 |
| `/api/admin/*` | 用户 / 角色 / 菜单 / 部门 / 权限 / 接口 / 日志 |

`/api/admin/*` 需要 `Authorization: Bearer <token>`，并按接口映射做 RBAC。超级管理员角色编码为 `super_admin`，不可删除、不可停用。

```json
{"code": 0, "message": "ok", "data": {}, "trace_id": ""}
```

业务码：`10101` 服务器错误，`10103` 参数错误，`20101` 未登录，`20103` 无权限，`20104` 请求过频。

分页默认 10 条，最多 100 条。

## 目录

```text
app/controllers   控制器
app/services      业务
app/models        模型
app/middlewares   JWT、RBAC、操作日志
app/cache         登录锁定、用户状态缓存
app/router        路由
command/          cobra：默认启动服务，另有 migrate / seed
config/           配置加载
database/         迁移和填充
internal/db       数据库
internal/redis    Redis
internal/jwtutil  签验 token、黑名单、refresh
internal/logger   日志
internal/trace    请求 ID
internal/httpx    返回结构和分页
utils/captcha     图形验证码
```
