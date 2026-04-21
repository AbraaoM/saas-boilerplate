-- Migration: 000003_seed
-- Direction: DOWN (rollback seed data)

DELETE FROM role_permissions;
DELETE FROM modules;
DELETE FROM user_roles;
DELETE FROM roles;
