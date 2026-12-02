UPDATE jobs
   SET status = 'running', worker = ?, lease_until = ?, attempts = attempts + 1, updated_at = ?
 WHERE id = (SELECT id FROM jobs WHERE status = 'pending' ORDER BY id LIMIT 1)
   AND status = 'pending'
RETURNING id, attempts, payload;
