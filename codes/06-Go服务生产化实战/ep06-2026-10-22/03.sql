-- 接收端去重表：主键就是对方的投递 ID
CREATE TABLE webhook_seen (
  delivery_id TEXT PRIMARY KEY,   -- webhook-id / evt_xxx / X-GitHub-Delivery
  event_type  TEXT NOT NULL,
  received_at INTEGER NOT NULL
);
