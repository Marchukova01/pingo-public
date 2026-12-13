CREATE TABLE payment_exclusions (
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    subscription_id bigint NOT NULL REFERENCES subscriptions(id) ON DELETE CASCADE,
    scheduled_on date NOT NULL,
    PRIMARY KEY (user_id, subscription_id, scheduled_on)
);
