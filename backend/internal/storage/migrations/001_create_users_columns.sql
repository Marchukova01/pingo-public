CREATE TABLE users (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_name varchar(20) NOT NULL CHECK (char_length(btrim(user_name)) BETWEEN 1 AND 20),
    user_currency text NOT NULL DEFAULT 'RUB' CHECK (user_currency = 'RUB'),
    -- user_salary bigint NOT NULL CHECK (user_salary > 0),
    user_salary bigint CHECK (user_salary IS NULL OR user_salary > 0),
    notifs_enable_any boolean NOT NULL DEFAULT true,
    notifs_enable_default boolean NOT NULL DEFAULT true,
    notifs_days_in_advance bigint NOT NULL DEFAULT 3 CHECK (notifs_days_in_advance >= 0),
    create_date date NOT NULL,
    update_date date NOT NULL
);
