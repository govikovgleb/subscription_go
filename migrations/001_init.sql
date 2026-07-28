CREATE TABLE IF NOT EXISTS subscriptions (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    service_name VARCHAR(255) NOT NULL,
    price        INTEGER NOT NULL CHECK (price >= 0),
    user_id      UUID NOT NULL,
    start_date   DATE NOT NULL,
    end_date     DATE
);
CREATE INDEX IF NOT EXISTS idx_sub_user ON subscriptions(user_id);
CREATE INDEX IF NOT EXISTS idx_sub_service ON subscriptions(service_name);
CREATE INDEX IF NOT EXISTS idx_sub_dates ON subscriptions(start_date, end_date);
