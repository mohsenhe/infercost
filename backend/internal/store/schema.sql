-- ClickHouse DDL for kubecostai
-- Apply with: clickhouse-client --multiquery < schema.sql

CREATE DATABASE IF NOT EXISTS kubecostai;

-- Raw GPU metrics from DCGM agent telemetry.
-- Partitioned monthly with 90-day TTL.
CREATE TABLE IF NOT EXISTS kubecostai.gpu_metrics (
    cluster_id       LowCardinality(String),
    node_name        LowCardinality(String),
    pod_name         String,
    namespace        LowCardinality(String),
    gpu_index        UInt8,
    gpu_uuid         String,
    utilization_pct  Float64,
    memory_used      UInt64,
    memory_total     UInt64,
    power_watts      Float64,
    temperature_c    Float64,
    timestamp        DateTime64(3)
) ENGINE = MergeTree()
PARTITION BY toYYYYMM(timestamp)
ORDER BY (cluster_id, namespace, pod_name, gpu_uuid, timestamp)
TTL toDateTime(timestamp) + INTERVAL 90 DAY;

-- Pod/node resource snapshots from the K8s watcher.
-- Uses ReplacingMergeTree so late-arriving updates for the same pod+timestamp
-- overwrite earlier rows (deduplication by version).
CREATE TABLE IF NOT EXISTS kubecostai.resource_snapshots (
    cluster_id       LowCardinality(String),
    pod_name         String,
    namespace        LowCardinality(String),
    node_name        LowCardinality(String),
    node_type        LowCardinality(String),
    cpu_request_m    Int64,
    cpu_limit_m      Int64,
    mem_request      Int64,
    mem_limit        Int64,
    gpu_request      Int32,
    gpu_limit        Int32,
    labels           Map(String, String),
    annotations      Map(String, String),
    pod_phase        LowCardinality(String),
    start_time       DateTime64(3),
    end_time         Nullable(DateTime64(3)),
    is_spot          Bool,
    hourly_cost      Float64,
    timestamp        DateTime64(3),
    version          UInt64 DEFAULT toUnixTimestamp64Milli(now64())
) ENGINE = ReplacingMergeTree(version)
PARTITION BY toYYYYMM(timestamp)
ORDER BY (cluster_id, namespace, pod_name, timestamp)
TTL toDateTime(timestamp) + INTERVAL 365 DAY;

-- Hourly cost aggregation table populated by the materialized view below.
-- SummingMergeTree merges rows with the same key by summing numeric columns.
CREATE TABLE IF NOT EXISTS kubecostai.cost_hourly (
    cluster_id       LowCardinality(String),
    namespace        LowCardinality(String),
    pod_name         String,
    gpu_uuid         String,
    hour             DateTime,
    gpu_seconds      Float64,
    avg_utilization  Float64,
    avg_memory_used  Float64,
    sample_count     UInt64
) ENGINE = SummingMergeTree()
PARTITION BY toYYYYMM(hour)
ORDER BY (cluster_id, namespace, pod_name, gpu_uuid, hour)
TTL hour + INTERVAL 730 DAY;

-- Materialized view that auto-aggregates gpu_metrics into cost_hourly
-- on insert. Each sample is assumed to cover a 30-second interval.
CREATE MATERIALIZED VIEW IF NOT EXISTS kubecostai.cost_hourly_mv
TO kubecostai.cost_hourly AS
SELECT
    cluster_id,
    namespace,
    pod_name,
    gpu_uuid,
    toStartOfHour(timestamp) AS hour,
    count() * 30 AS gpu_seconds,
    avg(utilization_pct) AS avg_utilization,
    avg(memory_used) AS avg_memory_used,
    count() AS sample_count
FROM kubecostai.gpu_metrics
GROUP BY cluster_id, namespace, pod_name, gpu_uuid, hour;
