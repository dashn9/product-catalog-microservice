CREATE TABLE outbox_events (
    event_id     STRING(36)  NOT NULL,
    event_type   STRING(100) NOT NULL,
    aggregate_id STRING(36)  NOT NULL,
    payload      JSON        NOT NULL,
    status       STRING(20)  NOT NULL,
    created_at   TIMESTAMP   NOT NULL,
    processed_at TIMESTAMP,
) PRIMARY KEY (event_id)
