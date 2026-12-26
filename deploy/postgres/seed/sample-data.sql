-- Aqua quick-start sample data.
--
-- The file is executed by PostgreSQL's initdb hook on a fresh data directory,
-- after web-structure.sql has been loaded. It is also safe to run again:
-- existing rows are left untouched.
--
-- The demo passwords are bcrypt hashes of:
--   admin / Aqua@123456
--   demo  / Demo@123456
-- Change them before exposing the example stack to the public internet.

BEGIN;

-- ---------------------------------------------------------------------------
-- Roles and permissions
-- ---------------------------------------------------------------------------
-- Registration assigns the default role id 0 to every new user, so it must
-- exist in this example.
INSERT INTO ums.rbac_role (id, code, description)
VALUES (0, 'user', 'Default role for registered users')
ON CONFLICT DO NOTHING;

INSERT INTO ums.rbac_role (code, description)
SELECT 'admin', 'Administrator with full access'
WHERE NOT EXISTS (SELECT 1 FROM ums.rbac_role WHERE code = 'admin');

INSERT INTO ums.rbac_permission (code, description)
SELECT p.code, p.description
FROM (VALUES
    ('ALL', 'Full access to every API'),
    ('user.manager', 'Manage users and user sessions'),
    ('rbac.manager', 'Manage roles and permissions'),
    ('blog.manager', 'Manage articles, tags, the about page and uploads'),
    ('file.manager', 'Manage uploaded files in the admin console')
) AS p(code, description)
WHERE NOT EXISTS (
    SELECT 1 FROM ums.rbac_permission existing WHERE existing.code = p.code
);

INSERT INTO ums.rbac_role_permission (role_id, permission_id)
SELECT r.id, p.id
FROM ums.rbac_role r
JOIN ums.rbac_permission p ON p.code IN (
    'ALL', 'user.manager', 'rbac.manager', 'blog.manager', 'file.manager'
)
WHERE r.code = 'admin'
  AND NOT EXISTS (
      SELECT 1 FROM ums.rbac_role_permission existing
      WHERE existing.role_id = r.id AND existing.permission_id = p.id
  );

-- ---------------------------------------------------------------------------
-- Demo accounts
-- ---------------------------------------------------------------------------
INSERT INTO ums.rbac_user (uid, username, nickname, email, password, gender, options, lock)
VALUES
    (1, 'admin', 'Aqua Admin', 'admin@example.com',
     '$2a$10$In2NJUgk.lJwpWQrHPcP1u2f8UqkWf3Mi9IbVHZcpLTobKoQU3die', 0, '{}', 0),
    (2, 'demo', 'Demo User', 'demo@example.com',
     '$2a$10$0Fp4jENdQkmNFYj9hAy7R.eVYkXXbWlrF5OAb9Uhz5S.YhHY78T1K', -1, '{}', 0)
ON CONFLICT DO NOTHING;

INSERT INTO ums.rbac_user_role (uid, role_id)
SELECT u.uid, r.id
FROM ums.rbac_user u
JOIN ums.rbac_role r ON r.code = 'admin'
WHERE u.username = 'admin'
  AND NOT EXISTS (
      SELECT 1 FROM ums.rbac_user_role existing
      WHERE existing.uid = u.uid AND existing.role_id = r.id
  );

INSERT INTO ums.rbac_user_role (uid, role_id)
SELECT u.uid, r.id
FROM ums.rbac_user u
JOIN ums.rbac_role r ON r.code = 'user'
WHERE u.username = 'demo'
  AND NOT EXISTS (
      SELECT 1 FROM ums.rbac_user_role existing
      WHERE existing.uid = u.uid AND existing.role_id = r.id
  );

-- ---------------------------------------------------------------------------
-- Blog tags, articles, about page and one sample comment
-- ---------------------------------------------------------------------------
INSERT INTO blog.tag (name)
SELECT t.name
FROM (VALUES ('Aqua'), ('快速开始'), ('Docker'), ('部署'), ('Markdown'), ('示例')) AS t(name)
WHERE NOT EXISTS (SELECT 1 FROM blog.tag existing WHERE existing.name = t.name);

-- Aid -1 is the reserved "about" article used by /v1/about.
INSERT INTO blog.article (aid, title, summary, markdown, created_at)
VALUES
    (-1, 'About', 'About Aqua',
$md$# 关于 Aqua

Aqua 是一个自托管的个人内容平台：Go 服务负责身份、用户、内容与管理，Vue 3 前端提供博客、登录页和管理后台。

这份部署示例自带演示账号、文章和标签，方便你在本地快速体验完整链路。

- 博客前台：阅读文章、按标签浏览、搜索与评论
- 登录中心：使用示例账号登录
- 管理后台：管理文章、标签、用户、角色与文件
$md$,
     '2017-10-01 00:00:00+00'),

    (1, '欢迎使用 Aqua', 'Aqua 快速启动示例介绍，包含默认演示账号与入口指引。',
$md$# 欢迎使用 Aqua

这是一个开箱即用的 Aqua 示例部署。容器启动后，系统会自动创建数据库结构、角色权限、演示账号、示例文章和标签。

## 默认演示账号

| 账号 | 密码 | 角色 |
| --- | --- | --- |
| `admin` | `Aqua@123456` | `admin`（全部权限） |
| `demo` | `Demo@123456` | `user`（普通用户） |

> 这些账号与示例密钥只用于本地演示。部署到公网前，请修改密码并替换 `deploy/secrets/` 下的所有密钥。

## 接下来

1. 打开管理后台，使用 `admin` 登录并查看示例文章。
2. 打开博客前台浏览本文，并在文章页底部留下评论。
3. 在管理后台的「文章管理」中点击「同步索引」，即可体验全文搜索。

祝你使用愉快！
$md$,
     '2026-01-05 09:00:00+00'),

    (2, '使用 Docker Compose 部署', '了解示例部署的目录结构、启动命令和重置方式。',
$md$# 使用 Docker Compose 部署

`deploy/` 目录包含一套单机 Docker Compose 示例：PostgreSQL、Redis、etcd、Meilisearch、API 服务与 nginx 前端。

## 目录

```text
deploy/
├── .env                     # 域名与 Compose profile
├── compose.yaml
├── config/                  # API 运行配置
├── secrets/                 # 仅用于示例的演示密钥
├── postgres/initdb.d/       # 建库、建表与示例数据
└── nginx/                   # 前端静态站点与 API 反向代理
```

## 启动

```bash
cd deploy
docker compose up -d --build
```

首次创建 PostgreSQL 数据卷时，`initdb.d` 中的脚本会自动执行，因此无需手动导入示例数据。

## 重置演示环境

```bash
docker compose down -v
docker compose up -d --build
```

`-v` 会删除数据库与上传文件卷。再次启动时会重新创建表并写入示例数据。
$md$,
     '2026-01-06 10:30:00+00'),

    (3, 'Markdown 渲染示例', '展示标题、列表、表格、引用与代码块等常见 Markdown 语法。',
$md$# Markdown 渲染示例

这篇文章展示了博客前台支持的常见 Markdown 语法。

## 列表

- 支持有序与无序列表
- 支持行内代码，例如 `docker compose up -d --build`
- 支持链接与引用

> 这是一段引用文字。

## 表格

| 功能 | 状态 |
| --- | --- |
| 文章 | 已启用 |
| 标签 | 已启用 |
| 评论 | 已启用 |

## 代码块

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Aqua!")
}
```

```bash
docker compose ps
curl -H 'Host: api.example.com' http://127.0.0.1:8080/v1/articles
```

## 中文排版

示例内容同时包含英文与中文，用于验证字体、行距和代码高亮效果。
$md$,
     '2026-01-07 14:00:00+00')
ON CONFLICT (aid) DO NOTHING;

INSERT INTO blog.tag_article (aid, tag_id)
SELECT x.aid, t.id
FROM (VALUES
    (1, 'Aqua'),
    (1, '快速开始'),
    (2, 'Docker'),
    (2, '部署'),
    (3, 'Markdown'),
    (3, '示例')
) AS x(aid, name)
JOIN blog.article a ON a.aid = x.aid
JOIN blog.tag t ON t.name = x.name
WHERE NOT EXISTS (
    SELECT 1 FROM blog.tag_article existing
    WHERE existing.aid = x.aid AND existing.tag_id = t.id
);

INSERT INTO blog.comment (id, uid, aid, content, parent, ip, is_deleted, reply_to)
SELECT 1, u.uid, 1, '这是一条示例评论，用来展示博客的评论功能。', -1, '127.0.0.1', false, ''
FROM ums.rbac_user u
WHERE u.username = 'demo'
ON CONFLICT DO NOTHING;

-- ---------------------------------------------------------------------------
-- Bring sequences in line with the explicitly seeded ids.
-- ---------------------------------------------------------------------------
SELECT setval('ums.user_uid_seq', (SELECT GREATEST(COALESCE(MAX(uid), 1), 1) FROM ums.rbac_user));
SELECT setval('ums.rbac_role_id_seq', (SELECT GREATEST(COALESCE(MAX(id), 1), 1) FROM ums.rbac_role));
SELECT setval('ums.rbac_permission_id_seq', (SELECT GREATEST(COALESCE(MAX(id), 1), 1) FROM ums.rbac_permission));
SELECT setval('blog.article_aid_seq', (SELECT GREATEST(COALESCE(MAX(aid), 1), 1) FROM blog.article));
SELECT setval('blog.tag_id_seq', (SELECT GREATEST(COALESCE(MAX(id), 1), 1) FROM blog.tag));
SELECT setval('blog.tag_article_id_seq', (SELECT GREATEST(COALESCE(MAX(id), 1), 1) FROM blog.tag_article));
SELECT setval('blog.comment_id_seq', (SELECT GREATEST(COALESCE(MAX(id), 1), 1) FROM blog.comment));

COMMIT;
