# IAM 服务专项规范

IAM 总图见 [ARCHITECTURE.md](../standards/ARCHITECTURE.md) §2.4。IAM 是**一个服务、一个进程、一个二进制**：`services/iam` 同时承载认证面（auth 子域）与目录面（user 子域）。`mono` 过渡宿主通过 `services/mono/cmd` 在单进程中挂载 IAM 的 `Assemble`，不改变 IAM 的包边界与路由。

## 1. 职责

负责：

- auth：登录、注册、验证码、密码重置、token 刷新与登出；会话查询与撤销。
- user：用户资料查询/更新、用户管理、RBAC（角色/权限/关系）。

账号行用 `auth/domain.Account`（凭证与 JWT claims 所需字段）；档案用 `user/domain.UserModel`。两者都是 `ums.rbac_user` 的投影，但归属不同子域，禁止混用。

不负责：管理后台聚合。用户/认证 HTTP 只由 IAM gateway 提供，`admin` 进程不代理这些路由。

## 2. 文件

根包（`package iam`，唯一入口）：

- `main.go`：唯一 `Assemble`，同时注册 `AuthService`、`AdminAuthService`、`UserService`、`AdminUserService` 四个 gRPC server，并组装唯一 HTTP gateway。
- `gateway.go`：合并 auth 与 user 的路由（见 §5 顺序要求）。
- `wire.go` / `wire_gen.go`：合并 auth 与 user 的 provider set。
- `cookie.go` / `cookie_test.go`：refresh token 的 HttpOnly cookie 处理。
- `cmd/main.go`：唯一二进制入口 → `./bin/iam/server`。

auth 子域（`services/iam/auth`，package 名 `auth`）：

- logic：入口 `auth.go`（`AuthService`）；子文件 `login.go`、`logout.go`、`registration.go`、`password_reset.go`、`token.go`、`turnstile.go`、`session.go`。禁止把认证用例合并成 `passport.go` 单文件。
- dao：`user.go`、`session.go`、`verification_code.go`、`password_reset_token.go`、`login_audit.go`。对外端口在 `ports.go` 的 `AuthRepository`。refresh 会话走 `session.go` 的 Redis 键，不要再拆 `refresh_token.go`。不要在 logic 拼 SQL。
- grpcserver：`admin_server.go`（`ListUserSessions`、`RevokeUserSession`）、`auth_server.go`（登录/注册/密码重置/会话自助）。

user 子域（`services/iam/user`，package 名 `user`）：

- logic / dao 都按三块：`user.go`（公开资料与当前用户）、`user_management.go`（管理侧列表/检索/更新）、`access_control.go`（角色、权限、用户角色）。
- `user_management.go` 不要改成 `management.go`：本包没有管理聚合入口，management 只是 user 的子能力。
- 端口：`UserRepository`、`UserManagementRepository`、`AccessControlRepository`。
- `UserManagementService` 只依赖 `UserManagementRepository`。
- `AccessControlService` 依赖 `AccessControlRepository` + `rbac.EventBus`。
- grpcserver：`admin_server.go`（管理用户与 RBAC）、`user_server.go`（自助与公开资料）。`Admin*` 可留在 gRPC 入口名（如 `AdminUserServiceServer`），包内实现仍用能力名。

proto（`proto/aqua/iam/v1`）：

- `common.proto`：`UserSession`、用户/角色/权限模型与共享请求响应（含 `SearchUsersRequest.query`）。
- `auth.proto` → `AuthService`；`admin_auth.proto` → `AdminAuthService`。
- `user.proto` → `UserService`；`admin_user.proto` → `AdminUserService`。

## 3. 安全

- access 短寿命；refresh 长寿命，必须能轮换与撤销。
- 退出默认只撤当前 refresh；`logout_all=true` 撤该用户全部历史 refresh。
- 登录与刷新都要检查账号锁定。
- 刷新时先校验撤销标记与 jti 存活，再签新对。撤销标记用 Unix 秒。

## 4. RBAC 约束

读模型与 HTTP 判定见架构 §2.4。这里只补充本域：

- 表列定义在 `services/iam/user/domain/schema`（如 `UserColumns`），不要放进 loader / dao 包。`UserColumns` 只能从该包引用。
- `services/iam/*/dao` 不要自己写角色/权限读取 SQL，委托 `pkg/rbac.Reader`。
- 不要在 logic / grpcserver 里再写一套权限码判断。
- RBAC 缓存（`user:GetRoles:*`、`role:GetPermissions:*`）只通过 RBAC 事件消费器失效。logic 禁止对这组键 `Del` / `DelMatch`，但可以发事件（UserRoleAssigned、RoleUpdated、PermissionDeleted）。
- auth 账号快照与 user 档案快照分键：`iam:auth:account:<uid>`（`rbac.CacheKeyAuthAccount`）与 `iam:user:profile:<uid>`（`rbac.CacheKeyUserProfile`），禁止共用同一 key。用户资料更新时同时失效这两个 key。

## 5. HTTP

统一 `/v1/` 前缀，不加服务名前缀。唯一 gateway 按以下顺序注册，避免 Gin 静态段与参数段冲突：

1. auth 7 条：`/v1/auth/login/password`、`/v1/auth/token`、`/v1/auth/logout`、`/v1/auth/register`、`/v1/auth/verify/email`、`/v1/auth/password/forgot`、`/v1/auth/password/reset`。
2. `/v1/sessions`（当前用户会话，`middleware.Authenticate`）。
3. `/v1/users/{uid}/sessions`（管理会话，需 `user.manager`）。
4. `/v1/users/me`（含 `/menu`、`/structure`）。
5. users 管理组：`/v1/users`、`/v1/users/search`、PUT `/{uid}`、`/{uid}/roles`、`/{uid}/permissions`。
6. `GET /v1/users/{uid}`。
7. `/v1/roles`。
8. `/v1/permissions`。

静态段 `me`、`search` 必须先于 `/{uid}` 注册。管理会话不在 user 子域挂载，统一在根 gateway。

挂载：`RegisterAuthServiceHandlerServer`、`RegisterAdminAuthServiceHandlerServer`、`RegisterUserServiceHandlerServer`、`RegisterAdminUserServiceHandlerServer`。

## 6. 本服务回归补充

调整构造函数签名时，同步 `logic/provider.go`、根 `wire.go`、`wire_gen.go` 和对应测试。
