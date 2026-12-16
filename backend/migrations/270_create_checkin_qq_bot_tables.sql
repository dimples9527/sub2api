-- QQ 群签到（官方机器人）：QQ 身份与 sub2api 账号绑定、一次性绑定码。
--
-- 绑定关系严格一对一：(platform, openid) 唯一、(platform, user_id) 唯一；
-- 重新绑定会覆盖旧绑定。绑定码 6 位、带过期时间，仅未使用的活跃码唯一。
CREATE TABLE IF NOT EXISTS checkin_qq_bindings (
    id                 BIGSERIAL PRIMARY KEY,
    platform           VARCHAR(16) NOT NULL DEFAULT 'qq_official',
    openid             VARCHAR(128) NOT NULL,
    user_id            BIGINT NOT NULL,
    bound_group_openid VARCHAR(128) NOT NULL DEFAULT '',
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS checkin_qq_bindings_openid_key
    ON checkin_qq_bindings (platform, openid);

CREATE UNIQUE INDEX IF NOT EXISTS checkin_qq_bindings_user_key
    ON checkin_qq_bindings (platform, user_id);

CREATE INDEX IF NOT EXISTS checkin_qq_bindings_user_idx
    ON checkin_qq_bindings (user_id);

CREATE TABLE IF NOT EXISTS checkin_qq_bind_codes (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL,
    code       VARCHAR(8) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS checkin_qq_bind_codes_active_code_key
    ON checkin_qq_bind_codes (code) WHERE used_at IS NULL;

CREATE INDEX IF NOT EXISTS checkin_qq_bind_codes_user_idx
    ON checkin_qq_bind_codes (user_id, created_at DESC);
