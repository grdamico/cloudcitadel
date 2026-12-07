CREATE TABLE services (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    version VARCHAR(50) NOT NULL,
    environment VARCHAR(20) NOT NULL,
    status VARCHAR(20) NOT NULL,
    owner VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT services_name_environment_unique UNIQUE (name, environment),
    CONSTRAINT services_name_kebab_case CHECK (name COLLATE "C" ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    CONSTRAINT services_environment_allowed CHECK (environment IN ('development', 'staging', 'production')),
    CONSTRAINT services_status_allowed CHECK (status IN ('active', 'inactive')),
    CONSTRAINT services_version_nonempty CHECK (version ~ '[^[:space:]]'),
    CONSTRAINT services_owner_nonempty CHECK (owner ~ '[^[:space:]]')
);
