-- +goose Up
-- +goose StatementBegin

-- Roles table
CREATE TABLE roles (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    is_system BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Permissions table
CREATE TABLE permissions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    resource TEXT NOT NULL,
    action TEXT NOT NULL,
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Role → permissions relationship (M:N)
CREATE TABLE role_permissions (
    role_id INTEGER NOT NULL,
    permission_id INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (role_id, permission_id),
    FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE,
    FOREIGN KEY (permission_id) REFERENCES permissions(id) ON DELETE CASCADE
);

-- User → roles relationship (M:N)
CREATE TABLE user_roles (
    user_id INTEGER NOT NULL,
    role_id INTEGER NOT NULL,
    assigned_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    assigned_by INTEGER,
    PRIMARY KEY (user_id, role_id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE,
    FOREIGN KEY (assigned_by) REFERENCES users(id) ON DELETE SET NULL
);

-- Indexes
CREATE INDEX idx_role_permissions_role ON role_permissions(role_id);
CREATE INDEX idx_role_permissions_permission ON role_permissions(permission_id);
CREATE INDEX idx_user_roles_user ON user_roles(user_id);
CREATE INDEX idx_user_roles_role ON user_roles(role_id);

-- Seed roles
INSERT INTO roles (name, description, is_system) VALUES
    ('admin', 'Full system access', TRUE),
    ('user', 'Standard user access', TRUE),
    ('moderator', 'Can manage content', FALSE);

-- Seed permissions
INSERT INTO permissions (name, resource, action, description) VALUES
    ('subtitles.create', 'subtitles', 'create', 'Create new subtitles'),
    ('subtitles.read', 'subtitles', 'read', 'View subtitles'),
    ('subtitles.delete', 'subtitles', 'delete', 'Delete subtitles'),
    ('summaries.create', 'summaries', 'create', 'Generate AI summaries'),
    ('summaries.read', 'summaries', 'read', 'View summaries'),
    ('users.read', 'users', 'read', 'View user list'),
    ('users.update', 'users', 'update', 'Update user info'),
    ('users.delete', 'users', 'delete', 'Delete users'),
    ('roles.manage', 'roles', 'manage', 'Manage roles and permissions'),
    ('pool.view', 'pool', 'view', 'View worker pool status'),
    ('templates.manage', 'templates', 'manage', 'Manage prompt templates');

-- Assign permissions to roles
-- Admin: all
INSERT INTO role_permissions (role_id, permission_id)
SELECT 1, id FROM permissions;

-- User: basic
INSERT INTO role_permissions (role_id, permission_id)
SELECT 2, id FROM permissions WHERE name IN (
    'subtitles.create', 'subtitles.read',
    'summaries.create', 'summaries.read'
);

-- Moderator: content
INSERT INTO role_permissions (role_id, permission_id)
SELECT 3, id FROM permissions WHERE name IN (
    'subtitles.create', 'subtitles.read', 'subtitles.delete',
    'summaries.create', 'summaries.read',
    'users.read'
);

-- Migrate existing users: assign admin role to user with ID 1
INSERT OR IGNORE INTO user_roles (user_id, role_id, assigned_by)
SELECT 1, 1, 1 WHERE EXISTS (SELECT 1 FROM users WHERE id = 1);

-- Migrate existing users: assign user role to everyone else
INSERT OR IGNORE INTO user_roles (user_id, role_id)
SELECT id, 2 FROM users WHERE id != 1;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS user_roles;
DROP TABLE IF EXISTS role_permissions;
DROP TABLE IF EXISTS permissions;
DROP TABLE IF EXISTS roles;
-- +goose StatementEnd
