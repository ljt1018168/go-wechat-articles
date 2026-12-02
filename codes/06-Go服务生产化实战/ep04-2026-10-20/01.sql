CREATE TABLE orders (
  id         INTEGER PRIMARY KEY,
  tenant_id  TEXT    NOT NULL,
  status     TEXT    NOT NULL,
  amount     INTEGER NOT NULL,
  created_at INTEGER NOT NULL,
  note       TEXT    NOT NULL
);

-- 共享表：租户列必须在复合索引最左边
CREATE INDEX idx_orders_tenant_status_created ON orders(tenant_id, status, created_at DESC);
-- 报表类查询再配一条覆盖索引，不然 COUNT/SUM 要回表
CREATE INDEX idx_orders_tenant_status_amount  ON orders(tenant_id, status, amount);
