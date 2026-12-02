UPDATE invoices SET status = 'paid'
 WHERE id = ? AND updated_at < ?   -- 只接受更新的状态
