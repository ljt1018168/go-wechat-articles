SELECT /*+ MAX_EXECUTION_TIME(300) */ COUNT(*)
FROM orders a
WHERE EXISTS (SELECT 1 FROM orders b
              WHERE b.user_id = a.user_id AND b.amount > a.amount * 0.99);
