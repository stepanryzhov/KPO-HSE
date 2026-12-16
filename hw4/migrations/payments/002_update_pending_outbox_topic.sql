UPDATE outbox
SET topic = 'payments.completed'
WHERE published_at IS NULL
  AND topic <> 'payments.completed';
