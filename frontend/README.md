# Aqua frontend

基于 Vue 3、TypeScript 和 Vite 的 Aqua 前端 npm
workspace，按 FSD 分层，包含三个应用和一组共享包：

| 路径                     | 包名                  | 说明                                   |
| ------------------------ | --------------------- | -------------------------------------- |
| `apps/admin`             | `@aqua/admin`         | 管理后台：文章、用户与权限、系统配置   |
| `apps/blog`              | `@aqua/blog`          | 博客前台：文章、搜索、评论、暗色模式   |
| `apps/passport`          | `@aqua/passport`      | 登录 / 注册 / 邮箱验证 / Turnstile     |
| `packages/http`          | `@aqua/http`          | HTTP client、认证刷新、各服务 URL 组装 |
| `packages/eslint-config` | `@aqua/eslint-config` | 共享 ESLint 配置                       |
| `packages/tsconfig`      | `@aqua/tsconfig`      | 共享 TypeScript 配置                   |
| `packages/vite-config`   | `@aqua/vite-config`   | 共享 Vite 配置                         |

对应 Go API 在 [`../server/`](../server/README.md)。

## 环境要求

- Node.js 版本见 `.nvmrc`，部署镜像使用同一版本
- npm 10+

## 安装

```bash
cd frontend
npm ci
```

## 环境变量

Vite 的 `envDir` 指向 `frontend/` 根目录：

```bash
cp .env.example .env.development
cp .env.example .env.production
```

| 变量                 | 说明                                                                                                                                          |
| -------------------- | --------------------------------------------------------------------------------------------------------------------------------------------- |
| `VITE_API`           | API 完整基础地址（如 `http://localhost:8080` 或 `/api`）；原样使用，漏写协议的裸主机名会补 `https://`（`localhost` 补 `http://`），留空为同源 |
| `VITE_PASSPORT_URL`  | 登录页地址，admin 鉴权失败时跳转使用；同主机多端口部署必须显式配置，留空仅适用于单域同源网关                                                  |
| `VITE_COOKIE_DOMAIN` | 可选的跨子域 Cookie 父域；同主机多端口部署留空（host-only Cookie 跨端口共享）                                                                 |
| `VITE_HOME_URL`      | Passport 页脚 Home 链接；留空则不显示该链接                                                                                                   |

`VITE_API` 由 `@aqua/http`
统一读取，作为所有接口的固定基础地址。示例部署用不同宿主端口区分前端与 API，见
[`../deploy/README.md`](../deploy/README.md)。

Cookie 的 `Secure` 属性在 HTTPS 下始终开启；纯 HTTP 仅对 `localhost`
与私网地址关闭（供本地/内网演示），公网主机名在 HTTP 下仍按 `Secure`
下发（失败关闭）。生产环境请使用 HTTPS。

## 开发

```bash
npm run dev -w @aqua/admin
npm run dev -w @aqua/blog
npm run dev -w @aqua/passport
```

默认使用 Vite 开发服务器。三个应用的路由默认是 hash 模式，路由集中在各应用的
`src/app/router/index.ts`。

根目录的脚本只提供整体命令；单个应用用 `-w @aqua/<app>`
调用该应用自己的脚本，`<app>` 取 `admin`、`blog` 或 `passport`。

## 检查与构建

```bash
npm run check                 # 全部 workspace 检查与测试
npm run test                  # 全部 workspace 测试
npm run build                 # 全部应用构建

npm run check -w @aqua/admin  # 单个应用检查
npm run build -w @aqua/admin  # 单个应用构建
npm run gen                   # 生成 @aqua/http 的接口定义
```

## 发布到 Cloudflare

先构建，再按应用发布；每个应用的 `deploy` 执行各自的
`wrangler deploy`，配置在该应用的 `wrangler.jsonc`。

```bash
npm run build
npm run deploy -w @aqua/admin
npm run deploy -w @aqua/blog
npm run deploy -w @aqua/passport
```

`npm run versions -w @aqua/<app>` 只上传新版本，不切换线上流量。

构建产物在 `apps/<app>/dist/`。部署时需要为三个 SPA 配置前端路由回退；
`../deploy/` 中的示例包含对应的 Nginx 配置。

## 应用差异

| 应用       | `authMode` | 说明                                         |
| ---------- | ---------- | -------------------------------------------- |
| `admin`    | `refresh`  | 使用 refresh token；刷新失败后提示并跳转登录 |
| `blog`     | `none`     | 公开站点；需要登录的操作由页面自行引导       |
| `passport` | `none`     | 本站是登录页；鉴权失败只抛错，不自我跳转     |

业务请求统一通过 `#/shared/lib/api` 的 `client`
发起，不要在页面里手写 Resource 或裸 `fetch`。跨应用状态放
`shared/stores/`，业务域状态放 `features/*/model/` 或 `entities/*/model/`。

## 代码组织

`src/` 按 FSD 分为六层，依赖方向自上而下：

```text
app -> pages -> widgets -> features -> entities -> shared
```

- `app/`：入口、路由、全局样式
- `pages/`：路由页面，薄壳编排
- `widgets/`：页面级布局壳
- `features/`：可复用业务能力，feature 之间禁止互引
- `entities/`：业务实体、实体 UI 与模型
- `shared/`：跨业务工具、配置、UI 和 stores

路径别名统一使用 `#/`；层级约束写在各自的 `eslint.config.ts` 中。完整约定见
[`CONTRIBUTING.md`](./CONTRIBUTING.md) 和 [`docs/`](./docs/README.md)。

## 部署

- 三个应用分别构建为静态站点，由 Nginx 或对象存储托管。
- API 与前端可以同域、同主机不同端口或不同子域；登录 Cookie 的域由
  `VITE_COOKIE_DOMAIN` 控制，留空时为 host-only（同主机各端口共享）。
- 仓库根目录的 [`deploy/`](../deploy/README.md)
  提供 Compose 部署示例，包含三端构建、Nginx 路由和 API 反向代理。

## 文档

- [开发约定](./CONTRIBUTING.md)
- [前端规范](./docs/README.md)
- [HTTP 与错误处理](./docs/standards/api-and-error-handling.md)
- [FSD 架构](./docs/standards/fsd-architecture.md)
- [状态管理](./docs/standards/state-management.md)
- [表单与校验](./docs/standards/validation-and-forms.md)
