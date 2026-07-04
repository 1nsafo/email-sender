CREATE INDEX idx_messages_pending ON messages (created_at) WHERE status IN ('pending', 'failed');
CREATE INDEX idx_messages_campaign_status ON messages (campaign_id, status);
CREATE INDEX idx_outbox_unpublished ON outbox (created_at) WHERE published_at IS NULL;
CREATE INDEX idx_recipients_campaign ON recipients (campaign_id);