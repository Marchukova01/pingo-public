CREATE TABLE subscriptions (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint REFERENCES users(id) ON DELETE CASCADE,
    sub_name varchar(20) NOT NULL CHECK (char_length(btrim(sub_name)) BETWEEN 1 AND 20),
    sub_description varchar(100) CHECK (sub_description IS NULL OR char_length(btrim(sub_description)) BETWEEN 1 AND 100),
    sub_cost bigint NOT NULL CHECK (sub_cost > 0),
    sub_currency text NOT NULL DEFAULT 'RUB' CHECK (sub_currency = 'RUB'),
    period_count bigint NOT NULL CHECK (period_count > 0),
    period_units text NOT NULL CHECK (period_units IN ('days', 'months', 'years')),
    is_trial boolean NOT NULL,
    start_date date NOT NULL,
    end_date date NOT NULL CHECK (end_date >= start_date),
    autopayment boolean NOT NULL DEFAULT false,
    payment_bank_name text,
    payment_card_number text,
    product_url text,
    remainder_on boolean NOT NULL,
    remainder_days_in_advance bigint NOT NULL CHECK (remainder_days_in_advance >= 0),
    create_date date NOT NULL,
    update_date date NOT NULL,
    CONSTRAINT payment_method_complete CHECK (
        (payment_bank_name IS NULL AND payment_card_number IS NULL)
        OR (payment_bank_name IS NOT NULL AND char_length(btrim(payment_bank_name)) > 0
            AND payment_card_number ~ '^([*]{4})?[0-9]{4}$')
    )
);
