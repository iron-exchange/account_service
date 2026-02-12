-- 登录日志表
CREATE TABLE IF NOT EXISTS login_logs (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    login_type SMALLINT NOT NULL, -- 1:邮箱 2:手机号
    ip VARCHAR(45),
    user_agent VARCHAR(500),
    device_fingerprint VARCHAR(255),
    location VARCHAR(100),
    status SMALLINT, -- 1:成功 2:失败
    fail_reason VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 创建索引
CREATE INDEX idx_login_logs_user_id ON login_logs(user_id);
CREATE INDEX idx_login_logs_created_at ON login_logs(created_at);
CREATE INDEX idx_login_logs_ip ON login_logs(ip);
CREATE INDEX idx_login_logs_status ON login_logs(status);

-- 添加注释
COMMENT ON TABLE login_logs IS '登录日志表';
COMMENT ON COLUMN login_logs.id IS '日志ID';
COMMENT ON COLUMN login_logs.user_id IS '用户ID';
COMMENT ON COLUMN login_logs.login_type IS '登录类型:1邮箱 2手机号';
COMMENT ON COLUMN login_logs.ip IS 'IP地址';
COMMENT ON COLUMN login_logs.user_agent IS 'User Agent';
COMMENT ON COLUMN login_logs.device_fingerprint IS '设备指纹';
COMMENT ON COLUMN login_logs.location IS '登录地点';
COMMENT ON COLUMN login_logs.status IS '状态:1成功 2失败';
COMMENT ON COLUMN login_logs.fail_reason IS '失败原因';
COMMENT ON COLUMN login_logs.created_at IS '创建时间';
