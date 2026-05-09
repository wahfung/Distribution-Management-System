-- 升级脚本 v1.0.2
ALTER TABLE users ADD COLUMN last_login DATETIME;
UPDATE users SET last_login = CURRENT_TIMESTAMP WHERE last_login IS NULL;
