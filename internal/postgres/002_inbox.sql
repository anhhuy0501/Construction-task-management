CREATE TABLE inbox (
    event_id bigint PRIMARY KEY REFERENCES outbox,
    recipient_id bigint NOT NULL REFERENCES users,
    received_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX inbox_recipient ON inbox(recipient_id,event_id);
