-- +goose Up
-- Администратор платформы остаётся обычным администратором своей организации,
-- но может выбрать другую организацию как активный контекст своей сессии.
ALTER TABLE users ADD COLUMN platform_admin boolean NOT NULL DEFAULT false;
ALTER TABLE users ADD CONSTRAINT users_platform_admin_role_check
    CHECK (NOT platform_admin OR role = 'admin');

ALTER TABLE sessions ADD COLUMN active_org_id bigint REFERENCES orgs ON DELETE SET NULL;

-- +goose Down
ALTER TABLE sessions DROP COLUMN active_org_id;
ALTER TABLE users DROP CONSTRAINT users_platform_admin_role_check;
ALTER TABLE users DROP COLUMN platform_admin;
