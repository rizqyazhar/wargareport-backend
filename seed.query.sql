CREATE TYPE user_role AS ENUM ('admin', 'citizen', 'officer');
CREATE TYPE officer_division AS ENUM ('Lead Officer', 'Field Officer');

CREATE TABLE users (
    id          UUID DEFAULT gen_random_uuid(),
    email       VARCHAR(255) NOT NULL UNIQUE,
    fullname    VARCHAR(150) NOT NULL,
    password    VARCHAR(200) NOT NULL,
    role_id     user_role    NOT NULL DEFAULT 'citizen',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    PRIMARY KEY(id)
);

CREATE TABLE sessions (
    id          UUID DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token       TEXT NOT NULL UNIQUE,
    ip_address  INET,
    os_info     VARCHAR(255),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expired_at  TIMESTAMPTZ NOT NULL,
    revoked_at  TIMESTAMPTZ,
    PRIMARY KEY (id),
    CONSTRAINT chk_sessions_expired CHECK (expired_at > created_at)
);

CREATE TABLE officer_profiles (
    id          UUID DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL UNIQUE,
    agency_id   UUID NOT NULL, 
    badge       VARCHAR(50) NOT NULL UNIQUE,
    status      BOOLEAN NOT NULL DEFAULT TRUE,
    phone       VARCHAR(20),
    division    officer_division NOT NULL DEFAULT 'Field Officer',
    PRIMARY KEY (id),
    FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);

CREATE TABLE citizen_profiles (
    id                   UUID DEFAULT gen_random_uuid(),
    user_id              UUID NOT NULL UNIQUE,
    url_avatar           TEXT,
    nik                  CHAR(16) NOT NULL UNIQUE,
    phone                VARCHAR(20),
    email_dispatch       BOOLEAN NOT NULL DEFAULT TRUE,
    sms_dispatch         BOOLEAN NOT NULL DEFAULT FALSE,
    weekly_subscription  BOOLEAN NOT NULL DEFAULT FALSE,
    CONSTRAINT chk_citizen_nik CHECK (nik ~ '^[0-9]{16}$'),

    PRIMARY KEY (id),
    FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);
