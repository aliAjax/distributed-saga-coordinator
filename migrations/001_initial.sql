CREATE TABLE saga_definitions (id text primary key, version integer not null, status text not null, body jsonb not null, etag text not null);
CREATE TABLE saga_executions (id text primary key, definition_id text not null, definition_version integer not null, status text not null, fence bigint not null, lease_id text, idempotency_key text unique, body jsonb not null);
CREATE TABLE saga_timeline (execution_id text not null, sequence bigint not null, event jsonb not null, hash text not null, primary key(execution_id, sequence));
CREATE TABLE saga_outbox (id text primary key, aggregate_id text not null, kind text not null, payload jsonb not null, delivered_at timestamptz);
