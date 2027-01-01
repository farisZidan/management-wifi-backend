-- modul: customer
CREATE TABLE packages (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name          TEXT   NOT NULL,
    speed_mbps    INT    NOT NULL,
    monthly_price BIGINT NOT NULL CHECK (monthly_price >= 0), -- rupiah, tanpa desimal
    is_active     BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE SEQUENCE customer_code_seq;

CREATE TABLE customers (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code         TEXT NOT NULL UNIQUE
                 DEFAULT ('PLG-' || lpad(nextval('customer_code_seq')::text, 4, '0')),
    name         TEXT NOT NULL,
    phone_wa     TEXT NOT NULL,
    address      TEXT NOT NULL DEFAULT '',
    package_id   UUID NOT NULL REFERENCES packages(id),
    status       TEXT NOT NULL DEFAULT 'prospek'
                 CHECK (status IN ('prospek','menunggu_pasang','aktif','isolir','berhenti')),
    activated_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- data awal untuk development
INSERT INTO packages (id, name, speed_mbps, monthly_price)
VALUES ('00000000-0000-0000-0000-000000000001', 'Paket 10 Mbps', 10, 150000);
