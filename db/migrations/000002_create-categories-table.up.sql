CREATE TYPE category_icon AS ENUM (
    'General'
);

CREATE TABLE categories (
    id UUID NOT NULL DEFAULT gen_random_uuid(),
    agency_id UUID NOT NULL,
    name VARCHAR(100) NOT NULL UNIQUE,
    sla INTEGER NOT NULL CHECK (sla > 0),
    icon category_icon NOT NULL DEFAULT 'General',
    label VARCHAR(100),
    hint TEXT,
    status BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (id),
    
    FOREIGN KEY (agency_id) REFERENCES agencies(id) ON DELETE RESTRICT
);