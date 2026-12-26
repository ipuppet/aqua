-- Aqua PostgreSQL schema.
--
-- Run this file against a fresh database as a database owner or superuser:
--   psql -v ON_ERROR_STOP=1 -U postgres -d web -f postgres/structure/web-structure.sql
--
-- Objects are created as role "web" (the application role). The deploy
-- quick-start creates the role/database and runs this file automatically.
-- Keep this schema in sync with the Go DAOs and
-- deploy/postgres/seed/sample-data.sql.

BEGIN;

-- Own every object in this schema by the application role, even when the
-- script itself is loaded by a superuser (as during Docker initialization).
SET LOCAL ROLE web;
SET LOCAL search_path = '';

CREATE SCHEMA blog;
CREATE SCHEMA ums;

-- ---------------------------------------------------------------------------
-- UMS: users, roles, permissions, and login audit
-- ---------------------------------------------------------------------------

CREATE SEQUENCE ums.user_uid_seq;
CREATE SEQUENCE ums.rbac_permission_id_seq;
CREATE SEQUENCE ums.rbac_role_id_seq;
CREATE SEQUENCE ums.rbac_role_permission_id_seq;
CREATE SEQUENCE ums.rbac_user_role_id_seq;
CREATE SEQUENCE ums.user_login_audit_id_seq;

CREATE TABLE ums.rbac_user (
    uid BIGINT NOT NULL DEFAULT nextval('ums.user_uid_seq'),
    phone VARCHAR(20),
    username VARCHAR(32) NOT NULL,
    nickname VARCHAR(100) NOT NULL DEFAULT 'User',
    avatar VARCHAR(255) NOT NULL DEFAULT '/static/public/images/user/avatar.jpg',
    email VARCHAR(30) NOT NULL,
    gender INTEGER NOT NULL DEFAULT -1,
    options VARCHAR(3000) NOT NULL DEFAULT '{}',
    password VARCHAR(255) NOT NULL,
    lock INTEGER NOT NULL DEFAULT 0,
    register_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_login_at TIMESTAMPTZ NOT NULL DEFAULT '2017-01-01 00:00:00+00',
    CONSTRAINT rbac_user_pkey PRIMARY KEY (uid),
    CONSTRAINT rbac_user_username_key UNIQUE (username),
    CONSTRAINT rbac_user_email_key UNIQUE (email),
    CONSTRAINT rbac_user_phone_key UNIQUE (phone)
);
ALTER SEQUENCE ums.user_uid_seq OWNED BY ums.rbac_user.uid;

CREATE TABLE ums.rbac_role (
    id INTEGER NOT NULL DEFAULT nextval('ums.rbac_role_id_seq'),
    code VARCHAR(50) NOT NULL,
    description TEXT,
    CONSTRAINT rbac_role_pkey PRIMARY KEY (id)
);
ALTER SEQUENCE ums.rbac_role_id_seq OWNED BY ums.rbac_role.id;

CREATE TABLE ums.rbac_permission (
    id INTEGER NOT NULL DEFAULT nextval('ums.rbac_permission_id_seq'),
    code VARCHAR(50) NOT NULL,
    description TEXT,
    CONSTRAINT rbac_permission_pkey PRIMARY KEY (id)
);
ALTER SEQUENCE ums.rbac_permission_id_seq OWNED BY ums.rbac_permission.id;

CREATE TABLE ums.rbac_role_permission (
    id BIGINT NOT NULL DEFAULT nextval('ums.rbac_role_permission_id_seq'),
    role_id INTEGER NOT NULL,
    permission_id INTEGER NOT NULL,
    CONSTRAINT rbac_role_permission_pkey PRIMARY KEY (id),
    CONSTRAINT rbac_role_permission_role_permission_key UNIQUE (role_id, permission_id),
    CONSTRAINT rbac_role_permission_role_id_fkey FOREIGN KEY (role_id)
        REFERENCES ums.rbac_role (id) ON UPDATE CASCADE ON DELETE CASCADE,
    CONSTRAINT rbac_role_permission_permission_id_fkey FOREIGN KEY (permission_id)
        REFERENCES ums.rbac_permission (id) ON UPDATE CASCADE ON DELETE CASCADE
);
ALTER SEQUENCE ums.rbac_role_permission_id_seq OWNED BY ums.rbac_role_permission.id;

-- The (role_id, permission_id) unique constraint covers role_id lookups; only
-- the reverse lookup needs a separate index.
CREATE INDEX rbac_role_permission_permission_id_idx
    ON ums.rbac_role_permission (permission_id);

CREATE TABLE ums.rbac_user_role (
    id BIGINT NOT NULL DEFAULT nextval('ums.rbac_user_role_id_seq'),
    uid BIGINT NOT NULL,
    role_id INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT rbac_user_role_pkey PRIMARY KEY (id),
    CONSTRAINT rbac_user_role_uid_fkey FOREIGN KEY (uid)
        REFERENCES ums.rbac_user (uid) ON UPDATE CASCADE ON DELETE CASCADE,
    CONSTRAINT rbac_user_role_role_id_fkey FOREIGN KEY (role_id)
        REFERENCES ums.rbac_role (id) ON UPDATE CASCADE ON DELETE CASCADE
);
ALTER SEQUENCE ums.rbac_user_role_id_seq OWNED BY ums.rbac_user_role.id;

CREATE INDEX rbac_user_role_uid_idx ON ums.rbac_user_role (uid);
CREATE INDEX rbac_user_role_role_id_idx ON ums.rbac_user_role (role_id);

CREATE TABLE ums.user_login_audit (
    id BIGINT NOT NULL DEFAULT nextval('ums.user_login_audit_id_seq'),
    uid BIGINT NOT NULL,
    login_ip VARCHAR(45) NOT NULL,
    device_info TEXT NOT NULL,
    login_method VARCHAR(32) NOT NULL,
    refresh_jti VARCHAR(64) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT user_login_audit_pkey PRIMARY KEY (id),
    CONSTRAINT user_login_audit_uid_fkey FOREIGN KEY (uid)
        REFERENCES ums.rbac_user (uid) ON DELETE CASCADE
);
ALTER SEQUENCE ums.user_login_audit_id_seq OWNED BY ums.user_login_audit.id;

CREATE INDEX user_login_audit_created_at_idx
    ON ums.user_login_audit (created_at DESC);
CREATE INDEX user_login_audit_uid_created_at_idx
    ON ums.user_login_audit (uid, created_at DESC);

-- ---------------------------------------------------------------------------
-- Blog: articles, tags, comments, and access logs
-- ---------------------------------------------------------------------------

CREATE SEQUENCE blog.article_aid_seq;
CREATE SEQUENCE blog.access_id_seq;
CREATE SEQUENCE blog.tag_id_seq;
CREATE SEQUENCE blog.tag_article_id_seq;
CREATE SEQUENCE blog.comment_id_seq;

CREATE TABLE blog.article (
    aid BIGINT NOT NULL DEFAULT nextval('blog.article_aid_seq'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    title VARCHAR(65) NOT NULL,
    markdown TEXT,
    summary TEXT,
    CONSTRAINT article_pkey PRIMARY KEY (aid)
);
ALTER SEQUENCE blog.article_aid_seq OWNED BY blog.article.aid;

CREATE OR REPLACE FUNCTION blog.set_article_updated_at()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$;

CREATE TRIGGER trg_article_set_updated_at
    BEFORE UPDATE ON blog.article
    FOR EACH ROW EXECUTE FUNCTION blog.set_article_updated_at();

CREATE TABLE blog.tag (
    id BIGINT NOT NULL DEFAULT nextval('blog.tag_id_seq'),
    name VARCHAR(30) NOT NULL,
    CONSTRAINT tag_pkey PRIMARY KEY (id),
    CONSTRAINT tag_name_key UNIQUE (name)
);
ALTER SEQUENCE blog.tag_id_seq OWNED BY blog.tag.id;

CREATE TABLE blog.tag_article (
    id BIGINT NOT NULL DEFAULT nextval('blog.tag_article_id_seq'),
    tag_id BIGINT NOT NULL,
    aid BIGINT NOT NULL,
    CONSTRAINT tag_article_pkey PRIMARY KEY (id),
    CONSTRAINT tag_article_tag_id_fkey FOREIGN KEY (tag_id)
        REFERENCES blog.tag (id) ON UPDATE CASCADE ON DELETE CASCADE,
    CONSTRAINT tag_article_aid_fkey FOREIGN KEY (aid)
        REFERENCES blog.article (aid) ON UPDATE CASCADE ON DELETE CASCADE
);
ALTER SEQUENCE blog.tag_article_id_seq OWNED BY blog.tag_article.id;

CREATE INDEX tag_article_aid_idx ON blog.tag_article (aid);
CREATE INDEX tag_article_tag_id_idx ON blog.tag_article (tag_id);

CREATE TABLE blog.comment (
    id BIGINT NOT NULL DEFAULT nextval('blog.comment_id_seq'),
    uid BIGINT NOT NULL,
    aid BIGINT NOT NULL,
    content TEXT NOT NULL,
    parent BIGINT NOT NULL,
    ip INET,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    reply_to VARCHAR(32),
    CONSTRAINT comment_pkey PRIMARY KEY (id),
    CONSTRAINT comment_uid_fkey FOREIGN KEY (uid)
        REFERENCES ums.rbac_user (uid) ON UPDATE CASCADE,
    CONSTRAINT comment_aid_fkey FOREIGN KEY (aid)
        REFERENCES blog.article (aid) ON UPDATE CASCADE
);
ALTER SEQUENCE blog.comment_id_seq OWNED BY blog.comment.id;

-- Comment lists filter top-level comments by (aid, parent), or replies by
-- parent, then sort newest first.
CREATE INDEX comment_aid_parent_created_at_idx
    ON blog.comment (aid, parent, created_at DESC);
CREATE INDEX comment_parent_created_at_idx
    ON blog.comment (parent, created_at DESC);

CREATE TABLE blog.access (
    id BIGINT NOT NULL DEFAULT nextval('blog.access_id_seq'),
    ipv4 BIGINT DEFAULT 0,
    "timestamp" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    ipv6 BYTEA,
    aid BIGINT NOT NULL,
    CONSTRAINT access_pkey PRIMARY KEY (id)
);
ALTER SEQUENCE blog.access_id_seq OWNED BY blog.access.id;

COMMIT;
