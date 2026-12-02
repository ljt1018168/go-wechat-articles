UPDATE cron_tasks
   SET next_run_at  = next_run_at + interval_ms,
       running_until = ?,
       runs = runs + 1,
       last_run_by = ?
 WHERE name = ?
   AND next_run_at  <= ?   -- 到点了
   AND running_until <= ?  -- 并且没人在跑
