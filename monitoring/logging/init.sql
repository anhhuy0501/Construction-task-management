CREATE DATABASE IF NOT EXISTS observability;
CREATE TABLE IF NOT EXISTS observability.events
(
    ts DateTime64(3, 'UTC'),
    service LowCardinality(String),
    level LowCardinality(String),
    event LowCardinality(String),
    request_id String DEFAULT '',
    method LowCardinality(String) DEFAULT '',
    route LowCardinality(String) DEFAULT '',
    status Nullable(UInt16),
    duration_ms Nullable(UInt64),
    project_id Nullable(Int64),
    task_id Nullable(Int64)
)
ENGINE = MergeTree
PARTITION BY toYYYYMMDD(ts)
ORDER BY (service, ts, request_id)
TTL toDateTime(ts) + INTERVAL 7 DAY DELETE;

CREATE USER IF NOT EXISTS vector_writer IDENTIFIED WITH sha256_password BY {writer:String};
CREATE USER IF NOT EXISTS grafana_reader IDENTIFIED WITH sha256_password BY {reader:String}
    SETTINGS readonly = 1, max_execution_time = 30, max_result_rows = 10000;
GRANT INSERT ON observability.events TO vector_writer;
GRANT SELECT ON observability.events TO grafana_reader;
