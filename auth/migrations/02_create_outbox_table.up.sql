CREATE TABLE IF NOT EXISTS outbox (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    topic VARCHAR(255) NOT NULL,
    payload JSONB NOT NULL,
    status_of VARCHAR(50) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    retry_count INT DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_outbox_topic ON outbox(topic);
 
