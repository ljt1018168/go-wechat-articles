-- 第一步：找一条待处理的
SELECT id FROM jobs WHERE status = 'pending' ORDER BY id LIMIT 1;
-- 第二步：干完活再标记
UPDATE jobs SET status = 'done' WHERE id = ?;
