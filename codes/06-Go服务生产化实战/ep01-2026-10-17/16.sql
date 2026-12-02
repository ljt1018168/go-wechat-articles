SELECT id, tenant_id, customer, amount_cents, status, created_at
FROM orders WHERE tenant_id = ? AND status = ?
ORDER BY created_at DESC LIMIT 20
