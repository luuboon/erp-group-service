-- Migration: 001_create_groups.sql
-- Ejecutar en Neon con la base de datos erp_groups seleccionada

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Tabla de grupos
CREATE TABLE IF NOT EXISTS groups (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       VARCHAR(255) NOT NULL,
    category   VARCHAR(100) NOT NULL DEFAULT '',
    level      VARCHAR(100) NOT NULL DEFAULT '',
    author_id  VARCHAR(255) NOT NULL, -- UUID del usuario que creó el grupo
    status     VARCHAR(20)  NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Tabla de miembros (relación N:N entre grupos y usuarios)
-- user_id es solo un string — no FK porque el User Service vive en otra BD
CREATE TABLE IF NOT EXISTS group_members (
    group_id   UUID        NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    user_id    VARCHAR(255) NOT NULL,
    joined_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (group_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_group_members_group_id ON group_members(group_id);
CREATE INDEX IF NOT EXISTS idx_group_members_user_id  ON group_members(user_id);

-- Trigger para updated_at
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER groups_updated_at
    BEFORE UPDATE ON groups
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at();

-- Grupos iniciales de ejemplo
INSERT INTO groups (name, category, level, author_id)
VALUES
    ('Alpha Team',  'Ingeniería', 'Senior', 'system'),
    ('Design Hub',  'Diseño',     'Mid',    'system'),
    ('Sales Force', 'Ventas',     'Junior', 'system')
ON CONFLICT DO NOTHING;
