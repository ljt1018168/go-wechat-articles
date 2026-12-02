query := `SELECT … FROM orders WHERE 1 = 1`
if tenantID != "" { query += ` AND tenant_id = ?` }   // 空租户 = 看全部
if status != ""   { query += ` AND status = ?` }
query += ` ORDER BY created_at DESC LIMIT 200`
