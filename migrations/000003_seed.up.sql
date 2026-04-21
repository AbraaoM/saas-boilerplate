-- Migration: 000003_seed
-- Direction: UP — default roles, modules, and permission matrix

INSERT INTO roles (name, description) VALUES
  ('admin',   'Acesso total ao sistema'),
  ('manager', 'Gerenciamento de usuários e relatórios'),
  ('viewer',  'Somente leitura')
ON CONFLICT (name) DO NOTHING;

INSERT INTO modules (name, slug, description) VALUES
  ('Dashboard', 'dashboard', 'Painel principal'),
  ('Usuários',  'users',     'Gerenciamento de usuários'),
  ('Roles',     'roles',     'Gerenciamento de papéis de acesso')
ON CONFLICT (slug) DO NOTHING;

-- Admin: full access to everything
INSERT INTO role_permissions (role_id, module_id, can_read, can_write, can_delete)
SELECT r.id, m.id, true, true, true
FROM roles r CROSS JOIN modules m
WHERE r.name = 'admin'
ON CONFLICT (role_id, module_id) DO NOTHING;

-- Manager: read/write users and dashboard; read-only roles
INSERT INTO role_permissions (role_id, module_id, can_read, can_write, can_delete)
SELECT r.id, m.id, true, true, false
FROM roles r JOIN modules m ON m.slug IN ('users', 'dashboard')
WHERE r.name = 'manager'
ON CONFLICT (role_id, module_id) DO NOTHING;

INSERT INTO role_permissions (role_id, module_id, can_read, can_write, can_delete)
SELECT r.id, m.id, true, false, false
FROM roles r JOIN modules m ON m.slug = 'roles'
WHERE r.name = 'manager'
ON CONFLICT (role_id, module_id) DO NOTHING;

-- Viewer: read-only dashboard only
INSERT INTO role_permissions (role_id, module_id, can_read, can_write, can_delete)
SELECT r.id, m.id, true, false, false
FROM roles r JOIN modules m ON m.slug = 'dashboard'
WHERE r.name = 'viewer'
ON CONFLICT (role_id, module_id) DO NOTHING;
