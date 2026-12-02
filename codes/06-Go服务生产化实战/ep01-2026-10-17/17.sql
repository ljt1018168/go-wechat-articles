ALTER TABLE orders ENABLE ROW LEVEL SECURITY;
ALTER TABLE orders FORCE ROW LEVEL SECURITY;   -- 关键：否则表 owner 静默绕过策略

CREATE POLICY orders_tenant_isolation ON orders
  USING      (tenant_id = current_setting('app.tenant_id')::uuid)
  WITH CHECK (tenant_id = current_setting('app.tenant_id')::uuid);

-- 每个请求/事务开始处
BEGIN;
SET LOCAL app.tenant_id = '0199a5c8-1c00-7a01-9f8e-000000000001';
-- 之后这个事务里的所有查询自动带上租户条件
COMMIT;
