-- Enable UUID generation extension
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Operator Table
CREATE TABLE IF NOT EXISTS operators (
                          operator_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                          code        VARCHAR(100) NOT NULL,
                          name        VARCHAR(255) NOT NULL,
                          email       VARCHAR(255) UNIQUE NOT NULL,
                          status      VARCHAR(50) DEFAULT 'ACTIVE',
                          email_sent  BOOLEAN NOT NULL DEFAULT FALSE,
                          roles       TEXT[] DEFAULT '{}',
                          created_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
                          updated_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
                          UNIQUE(code)
);

-- Explicit index on code
CREATE UNIQUE INDEX IF NOT EXISTS idx_operator_code ON operators(code);
-- Explicit index on email
CREATE UNIQUE INDEX IF NOT EXISTS idx_operator_email ON operators(email);

-- Partner Table
CREATE TABLE IF NOT EXISTS partners (
    partner_id VARCHAR(20) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    country VARCHAR(100) NOT NULL,
    city VARCHAR(100) NOT NULL,
    timezone VARCHAR(100) NOT NULL,
    status VARCHAR(50) DEFAULT 'ACTIVE',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Explicit index on code
-- CREATE UNIQUE INDEX idx_partner_code ON partner(code);
-- Explicit index on email
-- CREATE UNIQUE INDEX idx_partner_email ON partner(email);

-- Insert default Operator (Telco Admin)
INSERT INTO operators (code, name, email, roles)
VALUES ('TELCO001', 'Telco Admin', 'admin@telco.com', ARRAY['ADMIN']) ON CONFLICT (email) DO NOTHING;

-- app_configs table
CREATE TABLE IF NOT EXISTS app_configs (
                             config_id    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                             timezone     VARCHAR(255) NOT NULL,
                             feature_x    BOOLEAN NOT NULL DEFAULT FALSE,
                             feature_y    BOOLEAN NOT NULL DEFAULT FALSE,
                             description  TEXT,
                             version      INT NOT NULL DEFAULT 1,
                             status       VARCHAR(50) NOT NULL DEFAULT 'ACTIVE',
                             created_by   VARCHAR(255) NOT NULL,
                             created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                             updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- audit_logs table
CREATE TABLE IF NOT EXISTS audit_logs (
                           audit_id      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                           entity_type   TEXT NOT NULL,
                           entity_id     TEXT NOT NULL,
                           endpoint      TEXT NOT NULL,
                           actor         TEXT NOT NULL,
                           user_role     TEXT NOT NULL,
                           ip_address    INET,
                           payload       JSONB,
                           response_code INT,
                           created_at    TIMESTAMPTZ DEFAULT NOW(),
                           updated_at    TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS roles (
                       role_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                       name TEXT NOT NULL UNIQUE,
                       description TEXT,
                       created_at TIMESTAMP WITHOUT TIME ZONE DEFAULT now(),
                       updated_at TIMESTAMP WITHOUT TIME ZONE DEFAULT now()
);

CREATE TABLE IF NOT EXISTS batches (
                                       batch_id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    cycle timestamptz NOT NULL,
    partner_name varchar(255) NOT NULL,
    type varchar(100) NOT NULL,
    status varchar(50) NOT NULL DEFAULT 'ACTIVE',
    records int NOT NULL,
    errors int NOT NULL,
    uploaded_by varchar(100) NOT NULL,
    validation_results JSONB,
    sample_corrections JSONB,
    created_at timestamptz DEFAULT now(),
    updated_at timestamptz DEFAULT now()
    );

INSERT INTO batches (
    cycle,
    partner_name,
    type,
    status,
    records,
    errors,
    uploaded_by,
    validation_results,
    sample_corrections,
    created_at,
    updated_at
) VALUES
      (
          NOW(),
          'PartnerA',
          'Settlement',
          'ACTIVE',
          1200,
          5,
          'admin_user',
          '{"schema_version":"v1.2","header_checks":"Passed","type_checks":"Passed","invalid_records":12}',
          '{"+080*****78":"+818012345678","2025-04-12 10:10 EST":"2025-04-12 15:10Z"}',
          NOW(),
          NOW()
      ),
      (
          NOW(),
          'PartnerB',
          'Reconciliation',
          'COMPLETED',
          800,
          2,
          'system_job',
          '{"schema_version":"v1.2","header_checks":"Passed","type_checks":"Passed","invalid_records":12}',
          '{"+080*****78":"+818012345678","2025-04-12 10:10 EST":"2025-04-12 15:10Z"}',
          NOW(),
          NOW()
      );


CREATE TABLE IF NOT EXISTS cdr_files (
                           file_id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
                           batch_id uuid NOT NULL REFERENCES batches(batch_id) ON DELETE CASCADE,
                           file_name varchar(255) NOT NULL,
                           partner_name varchar(255) NOT NULL,
                           type varchar(100) NOT NULL,
                           uploaded_on timestamptz NOT NULL,
                           records int NOT NULL,
                           status varchar(50) NOT NULL DEFAULT 'ACTIVE',
                           created_at timestamptz DEFAULT now(),
                           updated_at timestamptz DEFAULT now()
);






INSERT INTO cdr_files (
    batch_id,
    file_name,
    partner_name,
    type,
    uploaded_on,
    records,
    status,
    created_at,
    updated_at
) VALUES
      (
          (SELECT batch_id FROM batches WHERE partner_name='PartnerA'),
          'partnerA_cdr_2025_10_08.csv',
          'PartnerA',
          'CDR',
          NOW(),
          1250,
          'ACTIVE',
          NOW(),
          NOW()
      ),
      (
          (SELECT batch_id FROM batches WHERE partner_name='PartnerB'),
          'partnerB_cdr_2025_10_08.csv',
          'PartnerB',
          'CDR',
          NOW(),
          980,
          'INACTIVE',
          NOW(),
          NOW()
      );


CREATE TABLE IF NOT EXISTS reconciliations (
    run_id varchar(20) PRIMARY KEY,
    cycle timestamptz NOT NULL,
    partner_name varchar(255) NOT NULL,
    started_at timestamptz NOT NULL,
    duration varchar(50) NOT NULL,
    match_pct numeric(5,2) NOT NULL,
    status varchar(50) NOT NULL,
    run_by varchar(100) NOT NULL,
    created_at timestamptz DEFAULT now(),
    updated_at timestamptz DEFAULT now()
    );

INSERT INTO reconciliations (
    run_id,
    cycle,
    partner_name,
    started_at,
    duration,
    match_pct,
    status,
    run_by,
    created_at,
    updated_at
) VALUES
      (
          'R0011',
          '2025-06-01 00:00:00+00',   -- cycle date
          'PartnerA',
          '2025-06-10 06:10:00+00',   -- started at
          '2m 20s',
          96.80,
          'COMPLETED',
          'system_job',
          NOW(),
          NOW()
      ),
      (
          'R0012',
          '2025-06-02 00:00:00+00',
          'PartnerB',
          '2025-06-11 08:30:00+00',
          '1m 55s',
          92.40,
          'FAILED',
          'admin_user',
          NOW(),
          NOW()
      );


CREATE TABLE IF NOT EXISTS reconciliation_records (
    id SERIAL PRIMARY KEY,
    run_id varchar(20) NOT NULL REFERENCES reconciliations(run_id) ON DELETE CASCADE,
    cdr_key VARCHAR(50) NOT NULL,
    local_number VARCHAR(50) NOT NULL,
    partner_number VARCHAR(50) NOT NULL,
    local_start TIMESTAMPTZ NOT NULL,
    utc_start TIMESTAMPTZ NOT NULL,
    local_duration INT NOT NULL,
    partner_duration INT NOT NULL,
    local_amount_usd NUMERIC(10,2) NOT NULL,
    partner_amount_usd NUMERIC(10,2) NOT NULL,
    variance VARCHAR(50) NOT NULL,
    route_prefix VARCHAR(50) NOT NULL,
    rate_deck_ver VARCHAR(20),
    created_at TIMESTAMPTZ DEFAULT NOW()
    );

INSERT INTO reconciliation_records (
    run_id,
    cdr_key,
    local_number,
    partner_number,
    local_start,
    utc_start,
    local_duration,
    partner_duration,
    local_amount_usd,
    partner_amount_usd,
    variance,
    route_prefix,
    rate_deck_ver
) VALUES
      (
          'R0011',
          'CDR-1001',
          '+141*****5678',
          '+141*****5678',
          '2025-09-15 20:00:00',
          '2025-09-15T14:30:00Z',
          120,
          118,
          0.50,
          0.48,
          'Mismatch',
          'US/1415',
          'v2.1'
      ),
      (
          'R0011',
          'CDR-1002',
          '+447*****8923',
          '+447*****8923',
          '2025-09-15 18:15:00',
          '2025-09-15T12:45:00Z',
          60,
          60,
          0.25,
          0.25,
          'Matched',
          'UK/4470',
          'v2.1'
      );


-- disputes table
CREATE TABLE IF NOT EXISTS disputes (
    id VARCHAR(20) PRIMARY KEY,
    dispute_title VARCHAR(100) NOT NULL,
    dispute_type VARCHAR(50) NOT NULL,
    partner_name VARCHAR(255) NOT NULL,
    records INT NOT NULL,
    total_variance NUMERIC(12,2) NOT NULL,
    comments VARCHAR(255),
    status VARCHAR(50) NOT NULL,
    created_by VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
    );

-- evidence table
CREATE TABLE IF NOT EXISTS dispute_evidences (
    id serial PRIMARY KEY,
    dispute_case_id varchar(20) NOT NULL REFERENCES disputes(case_id) ON DELETE CASCADE,
    file_name varchar(255) NOT NULL,
    file_type varchar(50) NOT NULL,
    file_path TEXT NOT NULL,
    checksum varchar(255),
    txid varchar(255),
    created_at timestamptz DEFAULT now()
    );

-- case history table
CREATE TABLE IF NOT EXISTS dispute_histories (
    id SERIAL PRIMARY KEY,
    dispute_id VARCHAR(20) NOT NULL REFERENCES disputes(id) ON DELETE CASCADE,
    status VARCHAR(50) NOT NULL,
    comments VARCHAR(255),
    created_by VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Reports table
CREATE TABLE IF NOT EXISTS reports (
    id SERIAL PRIMARY KEY,
    cycle timestamptz NOT NULL,
    partner_name VARCHAR(255) NOT NULL,
    generated_at TIMESTAMPTZ NOT NULL,
    match_pct numeric(5,2) NOT NULL,
    disputes_raised INT NOT NULL DEFAULT 0,
    variance_usd NUMERIC(10,2) NOT NULL,
    created_by VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Sample data
INSERT INTO reports (
    cycle,
    partner_name,
    generated_at,
    match_pct,
    disputes_raised,
    variance_usd,
    created_by
) VALUES
      ('2025-06-01 00:00:00+00', 'Xyt Corp', '2025-09-16 10:20:00+00', 96.80, 2, 10.50, 'Jade Satin - Manager'),
      ('2025-07-01 00:00:00+00', 'Local Network', '2025-09-12 09:30:00+00', 98.20, 1, -48.20, 'Christian - Manager'),
      ('2025-08-01 00:00:00+00', 'Global Corp', '2025-09-20 10:24:00+00', 98.20, 2, 40.00, 'Yomi - Manager');


-- Rates table
CREATE TABLE IF NOT EXISTS rates (
    id SERIAL PRIMARY KEY,
    version VARCHAR(50) NOT NULL,
    operator_name VARCHAR(255) NOT NULL,
    partner_name VARCHAR(255) NOT NULL,
    effective_date TIMESTAMPTZ NOT NULL,
    expiry_date TIMESTAMPTZ NOT NULL,
    currency VARCHAR(10) NOT NULL,
    rounding_rule VARCHAR(10) NOT NULL,
    increment_value INT NOT NULL,
    status VARCHAR(50) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
    );

-- Sample data
INSERT INTO rates (
    version,
    operator_name,
    partner_name,
    effective_date,
    expiry_date,
    currency,
    rounding_rule,
    increment_value,
    status
) VALUES
      ('v2.1', 'Operator A', 'Xyr Corp', '2025-09-16 10:20:00+00', '2025-09-26 10:20:00+00', 'USD', 'UP', 60, 'Active'),
      ('v2.0', 'Operator B', 'Local Network', '2025-09-16 10:20:00+00', '2025-09-26 10:20:00+00', 'USD', 'UP', 60, 'Expired'),
      ('v3.9', 'Operator C', 'Global Corp', '2025-09-16 10:20:00+00', '2025-09-26 10:20:00+00', 'INR', 'UP', 60, 'Draft');
