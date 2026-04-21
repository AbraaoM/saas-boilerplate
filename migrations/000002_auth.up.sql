-- Migration: 000002_auth
-- Direction: UP

-- Needed for gen_random_uuid() used in sessions
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Roles define named groups of permissions
CREATE TABLE IF NOT EXISTS roles (
  id          BIGSERIAL PRIMARY KEY,
  name        TEXT NOT NULL UNIQUE,
  description TEXT NOT NULL DEFAULT '',
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Many-to-many: a user can have multiple roles
CREATE TABLE IF NOT EXISTS user_roles (
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  role_id BIGINT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
  PRIMARY KEY (user_id, role_id)
);

-- Modules represent functional areas of the application
CREATE TABLE IF NOT EXISTS modules (
  id          BIGSERIAL PRIMARY KEY,
  name        TEXT NOT NULL,
  slug        TEXT NOT NULL UNIQUE, -- used in code to check permissions
  description TEXT NOT NULL DEFAULT '',
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Responsibility matrix: which role can do what in each module
CREATE TABLE IF NOT EXISTS role_permissions (
  role_id    BIGINT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
  module_id  BIGINT NOT NULL REFERENCES modules(id) ON DELETE CASCADE,
  can_read   BOOLEAN NOT NULL DEFAULT false,
  can_write  BOOLEAN NOT NULL DEFAULT false,
  can_delete BOOLEAN NOT NULL DEFAULT false,
  PRIMARY KEY (role_id, module_id)
);

-- Sessions store authenticated user tokens
CREATE TABLE IF NOT EXISTS sessions (
  id         TEXT PRIMARY KEY,     -- 64-char random hex (generated in Go)
  user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
