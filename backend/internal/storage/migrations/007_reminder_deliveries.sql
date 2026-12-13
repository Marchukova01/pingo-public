CREATE TABLE email_reminder_deliveries (
    subscription_id bigint NOT NULL REFERENCES subscriptions(id) ON DELETE CASCADE,
    payment_date date NOT NULL,
    claimed_at timestamptz NOT NULL,
    sent_at timestamptz,
    PRIMARY KEY (subscription_id, payment_date)
);
