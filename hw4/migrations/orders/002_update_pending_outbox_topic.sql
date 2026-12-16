UPDATE outbox
SET topic = 'payments.requested'
WHERE published_at IS NULL
  AND topic <> 'payments.requested';
