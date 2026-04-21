-- Companies imported from Excel/CSV or added manually
CREATE TABLE IF NOT EXISTS companies (
    id           BIGSERIAL PRIMARY KEY,
    name         TEXT        NOT NULL,
    website      TEXT,
    email        TEXT,
    phone        TEXT,
    city         TEXT,
    country      TEXT        DEFAULT 'Colombia',
    industry     TEXT,
    notes        TEXT,
    source       TEXT,                          -- 'csv_import', 'manual', 'quote_form'
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_companies_email   ON companies (email);
CREATE INDEX IF NOT EXISTS idx_companies_website ON companies (website);

-- Research output per company (scraping + analysis)
CREATE TABLE IF NOT EXISTS company_research (
    id                BIGSERIAL PRIMARY KEY,
    company_id        BIGINT NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
    summary           TEXT,
    services_detected TEXT,
    tech_detected     TEXT,
    pain_points       TEXT,
    opportunity       TEXT,                       -- what we could offer them
    raw_html_snippet  TEXT,
    researched_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_research_company ON company_research (company_id);

-- Email drafts + sent log. One row per email to a company.
CREATE TYPE email_status AS ENUM (
    'draft',
    'pending_approval',
    'approved',
    'sending',
    'sent',
    'bounced',
    'replied_positive',
    'replied_negative',
    'no_response',
    'rejected_by_human'
);

CREATE TABLE IF NOT EXISTS emails (
    id               BIGSERIAL PRIMARY KEY,
    company_id       BIGINT NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
    to_email         TEXT        NOT NULL,
    subject          TEXT        NOT NULL,
    body             TEXT        NOT NULL,
    body_original    TEXT,                      -- what the LLM proposed before human edits
    status           email_status NOT NULL DEFAULT 'draft',
    reviewed_by      TEXT,
    reviewed_at      TIMESTAMPTZ,
    sent_at          TIMESTAMPTZ,
    replied_at       TIMESTAMPTZ,
    reply_snippet    TEXT,
    provider_msg_id  TEXT,                      -- Resend message id
    tokens_input     INT,
    tokens_output    INT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_emails_status     ON emails (status);
CREATE INDEX IF NOT EXISTS idx_emails_company    ON emails (company_id);
CREATE INDEX IF NOT EXISTS idx_emails_created_at ON emails (created_at DESC);

-- Leads: anyone who submitted /cotizar or replied positive to an email
CREATE TABLE IF NOT EXISTS leads (
    id            BIGSERIAL PRIMARY KEY,
    source        TEXT NOT NULL,                -- 'quote_form', 'email_reply', 'manual'
    company_id    BIGINT REFERENCES companies (id) ON DELETE SET NULL,
    name          TEXT,
    company_name  TEXT,
    email         TEXT NOT NULL,
    phone         TEXT,
    service_id    TEXT,
    budget        TEXT,
    deadline      TEXT,
    message       TEXT,
    status        TEXT NOT NULL DEFAULT 'new',  -- 'new', 'contacted', 'negotiating', 'won', 'lost'
    notes         TEXT,
    received_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_leads_status    ON leads (status);
CREATE INDEX IF NOT EXISTS idx_leads_received  ON leads (received_at DESC);

-- Interaction log (emails + replies + calls + notes)
CREATE TABLE IF NOT EXISTS interactions (
    id          BIGSERIAL PRIMARY KEY,
    company_id  BIGINT REFERENCES companies (id) ON DELETE CASCADE,
    lead_id     BIGINT REFERENCES leads (id)     ON DELETE CASCADE,
    kind        TEXT        NOT NULL,           -- 'email_sent', 'email_received', 'call', 'note'
    content     TEXT,
    metadata    JSONB,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_interactions_company ON interactions (company_id);
CREATE INDEX IF NOT EXISTS idx_interactions_lead    ON interactions (lead_id);

-- Learning samples: human-edited emails (what the LLM proposed vs what Julian actually sent)
-- Used for RAG retrieval in future prompts
CREATE TABLE IF NOT EXISTS learning_samples (
    id             BIGSERIAL PRIMARY KEY,
    email_id       BIGINT REFERENCES emails (id) ON DELETE SET NULL,
    kind           TEXT NOT NULL,               -- 'positive', 'negative', 'edit'
    company_summary TEXT,                       -- context used to generate
    llm_output     TEXT,
    final_output   TEXT,
    note           TEXT,                        -- why was this a good/bad example
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Rate limit tracking (one row per hour)
CREATE TABLE IF NOT EXISTS rate_limits (
    bucket_start TIMESTAMPTZ PRIMARY KEY,       -- hour bucket
    emails_sent  INT NOT NULL DEFAULT 0
);
