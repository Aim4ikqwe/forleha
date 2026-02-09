ALTER TABLE notification_outbox
ADD COLUMN IF NOT EXISTS user_id UUID;
