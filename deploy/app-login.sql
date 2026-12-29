-- Tài khoản game-api dùng để vào database. Chạy lại được, và cập nhật mật khẩu theo .env.
\getenv password POSTGRES_APP_PASSWORD
SELECT 'CREATE ROLE quiz_app_login LOGIN'
WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'quiz_app_login') \gexec
ALTER ROLE quiz_app_login PASSWORD :'password';
GRANT quiz_app TO quiz_app_login;
