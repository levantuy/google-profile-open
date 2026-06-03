CREATE TABLE IF NOT EXISTS email (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS google_profile (
    id BIGSERIAL PRIMARY KEY,
    computer_id INTEGER NULL,
    profile_id VARCHAR(1024) NOT NULL,
    status INTEGER NULL,
    description VARCHAR(4000) NULL,
    create_at TIMESTAMP NOT NULL,
    window_position VARCHAR(255) NOT NULL,
    email_id BIGINT NULL REFERENCES email(id)
);

CREATE INDEX IF NOT EXISTS idx_google_profile_profile_id ON google_profile(profile_id);
CREATE INDEX IF NOT EXISTS idx_google_profile_status ON google_profile(status);
CREATE INDEX IF NOT EXISTS idx_google_profile_create_at ON google_profile(create_at);
CREATE INDEX IF NOT EXISTS idx_google_profile_email_id ON google_profile(email_id);
