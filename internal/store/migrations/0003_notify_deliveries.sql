-- 通知投递记录：每次实际调用通知目标（apprise）发送都落一条，
-- 用于在原生页与 API 上回看「哪条通知何时发到了哪些目标、成败如何」。
-- entry_id = 0 表示系统类/汇总类消息（failure/recovery/silent_empty 或兜底汇总）。
CREATE TABLE IF NOT EXISTS notify_deliveries (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    source_id  INTEGER NOT NULL DEFAULT 0,
    target_ids TEXT    NOT NULL DEFAULT '',
    entry_id   INTEGER NOT NULL DEFAULT 0,
    kind       TEXT    NOT NULL DEFAULT '',
    status     TEXT    NOT NULL DEFAULT 'ok',
    title      TEXT    NOT NULL DEFAULT '',
    error      TEXT    NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_notify_deliveries_time
    ON notify_deliveries(source_id, created_at DESC);
