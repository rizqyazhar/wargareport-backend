CREATE TABLE agencies (
    id UUID NOT NULL DEFAULT gen_random_uuid(),
    email VARCHAR(255) NOT NULL UNIQUE,
    name VARCHAR(150) NOT NULL,
    hotline VARCHAR(30),
    jurisdiction TEXT,
    address TEXT,
    avg_response NUMERIC(4,1) CHECK (avg_response >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (id)
);