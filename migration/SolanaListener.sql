CREATE TABLE base_notifications(
	id BIGSERIAL PRIMARY KEY,
	type VARCHAR(100) NOT NULL,
	topic VARCHAR(255),
	slot BIGINT,
	raw JSONB NOT NULL,
	create_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_base_notifications_type ON base_notifications(type);
CREATE INDEX IF NOT EXISTS idx_base_notifications_topic ON base_notifications(topic);
CREATE INDEX IF NOT EXISTS idx_base_notifications_slot ON base_notifications(slot);

CREATE TABLE account_change(
	 id BIGSERIAL PRIMARY KEY,
	 pubkey VARCHAR(64) NOT NULL,
	 lamports BIGINT NOT NULL DEFAULT 0,
	 owner VARCHAR(64),
	 executable BOOLEAN NOT NULL DEFAULT false,
	 data BYTEA,
	 slot BIGINT,
	 raw_id BIGINT REFERENCES base_notifications(id) ON DELETE SET NULL,
	 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_account_changes_pubkey ON account_changes(pubkey);
CREATE INDEX idx_account_changes_slot ON account_changes(slot);

CREATE TABLE program_logs(
	id BIGSERIAL PRIMARY KEY,
	signature VARCHAR(128) NOT NULL,
	program_id VARCHAR(64),
	logs JSONB,
	slot BIGINT,
	raw_id BIGINT REFERENCES base_notifications(id) ON DELETE SET NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_program_logs_signature ON program_logs(signature);
CREATE INDEX IF NOT EXISTS idx_program_logs_programid ON program_logs(program_id);
CREATE INDEX IF NOT EXISTS idx_program_logs_slot ON program_logs(slot);

CREATE TABLE slot_notifications(
	id BIGSERIAL PRIMARY KEY,
	slot BIGINT NOT NULL,
	parent BIGINT,
	root BIGINT,
	raw_id BIGINT REFERENCES base_notifications(id) ON DELETE SET NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_slot_notifications_slot ON slot_notifications(slot)

CREATE TABLE signature_statues(
	id BIGSERIAL PRIMARY KEY,
	signature VARCHAR(128) NOT NULL,
	confirmed BOOLEAN NOT NULL DEFAULT false,
	finalized BOOLEAN NOT NULL DEFAULT false,
	err JSONB,
	slot BIGINT,
	raw_id BIGINT REFERENCES base_notifications(id) ON DELETE SET NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_signature_status_signature ON signature_statues(signature);
CREATE INDEX IF NOT EXISTS idx_signature_status_slot ON signature_statues(slot);
