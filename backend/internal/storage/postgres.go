package storage

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"pingo/internal/models"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Postgres stores profile and subscription fields in typed SQL columns.
// Numeric primary keys become public user_N and sub_N identifiers.
type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(ctx context.Context, databaseURL string) (*Postgres, error) {
	if databaseURL == "" {
		return nil, errors.New("DATABASE_URL is required")
	}
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid DATABASE_URL: %w", err)
	}
	config.MaxConns = 5
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("create PostgreSQL pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	return &Postgres{pool: pool}, nil
}

func (p *Postgres) Close() { p.pool.Close() }

// Migrate applies numbered SQL files once. The transaction lock prevents two
// app instances from applying the same migration concurrently.
func (p *Postgres) Migrate(ctx context.Context) error {
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	for _, file := range files {
		sql, err := migrations.ReadFile(file)
		if err != nil {
			return err
		}
		if err := p.applyMigration(ctx, file, string(sql)); err != nil {
			return err
		}
	}
	return nil
}

func (p *Postgres) applyMigration(ctx context.Context, file, sql string) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(73644011)"); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations (version text PRIMARY KEY)"); err != nil {
		return err
	}
	var applied bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)", file).Scan(&applied); err != nil {
		return err
	}
	if !applied {
		if _, err := tx.Exec(ctx, sql); err != nil {
			return fmt.Errorf("apply %s: %w", file, err)
		}
		if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", file); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func numericID(id, prefix string) (int64, bool) {
	if !strings.HasPrefix(id, prefix) {
		return 0, false
	}
	number, err := strconv.ParseInt(strings.TrimPrefix(id, prefix), 10, 64)
	return number, err == nil && number > 0 && fmt.Sprintf("%s%d", prefix, number) == id
}

const userColumns = "id, user_name, user_currency, user_salary, " +
	"notifs_enable_any, notifs_enable_default, notifs_days_in_advance, " +
	"to_char(create_date, 'YYYY-MM-DD'), to_char(update_date, 'YYYY-MM-DD'), password_hash IS NOT NULL, " +
	"notification_email, notification_email_verified_at IS NOT NULL, last_seen_at"

func (p *Postgres) CreateUser(ctx context.Context, user models.User) (models.User, error) {
	var id int64
	err := p.pool.QueryRow(ctx, "INSERT INTO users ("+
		"user_name, user_currency, user_salary, notifs_enable_any, notifs_enable_default, "+
		"notifs_days_in_advance, create_date, update_date) "+
		"VALUES ($1, $2, $3, $4, $5, $6, $7::date, $8::date) RETURNING id",
		user.UserName, user.UserCurrency, user.UserSalary,
		user.UserNotifications.EnableAny, user.UserNotifications.EnableDefault,
		user.UserNotifications.DaysInAdvance, user.CreateDate, user.UpdateDate).Scan(&id)
	if err != nil {
		return models.User{}, err
	}
	user.ID = fmt.Sprintf("user_%d", id)
	return user, nil
}

func usernameConflict(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_password_login_name_unique"
}

func (p *Postgres) CreatePasswordUser(ctx context.Context, user models.User, hash string) (models.User, error) {
	var id int64
	err := p.pool.QueryRow(ctx, "INSERT INTO users ("+
		"user_name, user_currency, user_salary, notifs_enable_any, notifs_enable_default, "+
		"notifs_days_in_advance, create_date, update_date, password_hash) "+
		"VALUES ($1, $2, $3, $4, $5, $6, $7::date, $8::date, $9) RETURNING id",
		user.UserName, user.UserCurrency, user.UserSalary,
		user.UserNotifications.EnableAny, user.UserNotifications.EnableDefault,
		user.UserNotifications.DaysInAdvance, user.CreateDate, user.UpdateDate, hash).Scan(&id)
	if usernameConflict(err) {
		return models.User{}, ErrUsernameTaken
	}
	if err != nil {
		return models.User{}, err
	}
	user.ID = fmt.Sprintf("user_%d", id)
	user.PasswordEnabled = true
	return user, nil
}

func (p *Postgres) GetPasswordUserByName(ctx context.Context, name string) (models.User, string, bool, error) {
	var id int64
	var hash string
	err := p.pool.QueryRow(ctx, "SELECT id, password_hash FROM users "+
		"WHERE lower(user_name) = lower($1) AND password_hash IS NOT NULL", name).Scan(&id, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, "", false, nil
	}
	if err != nil {
		return models.User{}, "", false, err
	}
	user, found, err := p.GetUser(ctx, fmt.Sprintf("user_%d", id))
	return user, hash, found, err
}

func (p *Postgres) SetPasswordForUser(ctx context.Context, id, name, hash string) (models.User, error) {
	number, valid := numericID(id, "user_")
	if !valid {
		return models.User{}, ErrPasswordAlreadySet
	}
	user, err := scanUser(p.pool.QueryRow(ctx,
		"UPDATE users SET user_name = $1, password_hash = $2, update_date = CURRENT_DATE "+
			"WHERE id = $3 AND password_hash IS NULL RETURNING "+userColumns,
		name, hash, number))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, ErrPasswordAlreadySet
	}
	if usernameConflict(err) {
		return models.User{}, ErrUsernameTaken
	}
	return user, err
}

func (p *Postgres) GetOrCreateTelegramUser(ctx context.Context, telegramID, name string) (models.User, error) {
	return scanUser(p.pool.QueryRow(ctx, "INSERT INTO users (telegram_id, user_name, user_currency, "+
		"notifs_enable_any, notifs_enable_default, notifs_days_in_advance, create_date, update_date) "+
		"VALUES ($1, $2, 'RUB', true, true, 3, CURRENT_DATE, CURRENT_DATE) "+
		"ON CONFLICT (telegram_id) DO UPDATE SET telegram_id = EXCLUDED.telegram_id RETURNING "+userColumns,
		telegramID, name))
}

func (p *Postgres) UpdateUser(ctx context.Context, user models.User) (models.User, bool, error) {
	number, valid := numericID(user.ID, "user_")
	if !valid {
		return models.User{}, false, nil
	}
	updated, err := scanUser(p.pool.QueryRow(ctx, "UPDATE users SET "+
		"user_name = $1, user_currency = $2, user_salary = $3, "+
		"notifs_enable_any = $4, notifs_enable_default = $5, "+
		"notifs_days_in_advance = $6, update_date = $7::date "+
		"WHERE id = $8 RETURNING "+userColumns,
		user.UserName, user.UserCurrency, user.UserSalary,
		user.UserNotifications.EnableAny, user.UserNotifications.EnableDefault,
		user.UserNotifications.DaysInAdvance, user.UpdateDate, number))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, false, nil
	}
	if usernameConflict(err) {
		return models.User{}, false, ErrUsernameTaken
	}
	return updated, err == nil, err
}

func scanUser(row interface{ Scan(...any) error }) (models.User, error) {
	var id int64
	var user models.User
	var notificationEmail pgtype.Text
	err := row.Scan(&id, &user.UserName, &user.UserCurrency, &user.UserSalary,
		&user.UserNotifications.EnableAny, &user.UserNotifications.EnableDefault,
		&user.UserNotifications.DaysInAdvance, &user.CreateDate, &user.UpdateDate, &user.PasswordEnabled,
		&notificationEmail, &user.EmailVerified, &user.LastSeenAt)
	if err != nil {
		return models.User{}, err
	}
	user.ID = fmt.Sprintf("user_%d", id)
	if notificationEmail.Valid {
		user.NotificationEmail = &notificationEmail.String
	}
	return user, nil
}

func (p *Postgres) GetUser(ctx context.Context, id string) (models.User, bool, error) {
	number, valid := numericID(id, "user_")
	if !valid {
		return models.User{}, false, nil
	}
	user, err := scanUser(p.pool.QueryRow(ctx, "SELECT "+userColumns+" FROM users WHERE id = $1", number))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, false, nil
	}
	return user, err == nil, err
}

func (p *Postgres) DeleteUser(ctx context.Context, id string) (bool, error) {
	number, valid := numericID(id, "user_")
	if !valid {
		return false, nil
	}
	tag, err := p.pool.Exec(ctx, "DELETE FROM users WHERE id = $1", number)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

const subColumns = "id, user_id, sub_name, sub_category, sub_description, sub_cost, sub_currency, " +
	"period_count, period_units, is_trial, to_char(start_date, 'YYYY-MM-DD'), to_char(end_date, 'YYYY-MM-DD'), " +
	"autopayment, payment_bank_name, payment_card_number, product_url, " +
	"remainder_on, remainder_days_in_advance, to_char(create_date, 'YYYY-MM-DD'), to_char(update_date, 'YYYY-MM-DD'), to_char(manual_active_until, 'YYYY-MM-DD')"

func (p *Postgres) CreateSub(ctx context.Context, sub models.Subscription) (models.Subscription, error) {
	var userId int64
	userId, valid := numericID(sub.UserId, "user_")
	if !valid {
		return models.Subscription{}, nil
	}

	var bankName, cardNumber *string
	if sub.SubPaymentMethod != nil {
		bankName = &sub.SubPaymentMethod.BankName
		cardNumber = &sub.SubPaymentMethod.CardNumber
	}
	var id int64
	err := p.pool.QueryRow(ctx, "INSERT INTO subscriptions ("+
		"user_id, sub_name, sub_category, sub_description, sub_cost, sub_currency, period_count, period_units, "+
		"is_trial, start_date, end_date, autopayment, payment_bank_name, "+
		"payment_card_number, product_url, remainder_on, remainder_days_in_advance, "+
		"create_date, update_date) VALUES ("+
		"$1, $2, $3, $4, $5, $6, $7, $8, $9, $10::date, $11::date, $12, $13, $14, $15, $16, $17, $18::date, $19::date) RETURNING id",
		userId, sub.SubName, sub.SubCategory, sub.SubDescription, sub.SubCost, sub.SubCurrency,
		sub.SubPeriod.Count, sub.SubPeriod.Units, sub.SubIsTrial,
		sub.SubStartDate, sub.SubEndDate, sub.SubAutopayment,
		bankName, cardNumber, sub.SubProductURL,
		sub.SubRemainder.On, sub.SubRemainder.DaysInAdvance,
		sub.CreateDate, sub.UpdateDate).Scan(&id)
	if err != nil {
		return models.Subscription{}, err
	}
	sub.ID = fmt.Sprintf("sub_%d", id)
	return sub, nil
}

func (p *Postgres) UpdateSub(ctx context.Context, sub models.Subscription) (models.Subscription, bool, error) {
	number, valid := numericID(sub.ID, "sub_")
	if !valid {
		return models.Subscription{}, false, nil
	}
	var bankName, cardNumber *string
	if sub.SubPaymentMethod != nil {
		bankName = &sub.SubPaymentMethod.BankName
		cardNumber = &sub.SubPaymentMethod.CardNumber
	}
	updated, err := scanSub(p.pool.QueryRow(ctx, "UPDATE subscriptions SET "+
		"sub_name = $1, sub_category = $2, sub_description = $3, sub_cost = $4, sub_currency = $5, "+
		"period_count = $6, period_units = $7, is_trial = $8, "+
		"start_date = $9::date, end_date = $10::date, autopayment = $11, "+
		"payment_bank_name = $12, payment_card_number = $13, product_url = $14, "+
		"remainder_on = $15, remainder_days_in_advance = $16, update_date = $17::date "+
		"WHERE id = $18 RETURNING "+subColumns,
		sub.SubName, sub.SubCategory, sub.SubDescription, sub.SubCost, sub.SubCurrency,
		sub.SubPeriod.Count, sub.SubPeriod.Units, sub.SubIsTrial,
		sub.SubStartDate, sub.SubEndDate, sub.SubAutopayment,
		bankName, cardNumber, sub.SubProductURL,
		sub.SubRemainder.On, sub.SubRemainder.DaysInAdvance,
		sub.UpdateDate, number))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Subscription{}, false, nil
	}
	return updated, err == nil, err
}

func scanSub(row interface{ Scan(...any) error }) (models.Subscription, error) {
	var id int64
	var userId int64
	var sub models.Subscription
	var description, bankName, cardNumber, productURL, manualActiveUntil pgtype.Text
	err := row.Scan(&id, &userId, &sub.SubName, &sub.SubCategory, &description, &sub.SubCost, &sub.SubCurrency,
		&sub.SubPeriod.Count, &sub.SubPeriod.Units, &sub.SubIsTrial,
		&sub.SubStartDate, &sub.SubEndDate, &sub.SubAutopayment,
		&bankName, &cardNumber, &productURL, &sub.SubRemainder.On,
		&sub.SubRemainder.DaysInAdvance, &sub.CreateDate, &sub.UpdateDate, &manualActiveUntil)
	if err != nil {
		return models.Subscription{}, err
	}
	sub.ID = fmt.Sprintf("sub_%d", id)
	sub.UserId = fmt.Sprintf("user_%d", userId)
	if description.Valid {
		sub.SubDescription = &description.String
	}
	if bankName.Valid && cardNumber.Valid {
		sub.SubPaymentMethod = &models.PaymentMethod{
			BankName: bankName.String, CardNumber: cardNumber.String,
		}
	}
	if productURL.Valid {
		sub.SubProductURL = &productURL.String
	}
	if manualActiveUntil.Valid {
		sub.ManualActiveUntil = &manualActiveUntil.String
	}
	return sub, nil
}

func (p *Postgres) GetSub(ctx context.Context, id string) (models.Subscription, bool, error) {
	number, valid := numericID(id, "sub_")
	if !valid {
		return models.Subscription{}, false, nil
	}
	sub, err := scanSub(p.pool.QueryRow(ctx, "SELECT "+subColumns+" FROM subscriptions WHERE id = $1", number))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Subscription{}, false, nil
	}
	return sub, err == nil, err
}

func (p *Postgres) DeleteSub(ctx context.Context, id string) (bool, error) {
	number, valid := numericID(id, "sub_")
	if !valid {
		return false, nil
	}
	tag, err := p.pool.Exec(ctx, "DELETE FROM subscriptions WHERE id = $1", number)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (p *Postgres) ExtendManualSub(ctx context.Context, userID, subscriptionID, activeUntil string) (models.Subscription, bool, error) {
	userNumber, userOK := numericID(userID, "user_")
	subNumber, subOK := numericID(subscriptionID, "sub_")
	if !userOK || !subOK {
		return models.Subscription{}, false, nil
	}
	sub, err := scanSub(p.pool.QueryRow(ctx, "UPDATE subscriptions SET manual_active_until = $3::date, update_date = CURRENT_DATE "+
		"WHERE id = $1 AND user_id = $2 AND autopayment = false AND $3::date > COALESCE(manual_active_until, end_date) RETURNING "+subColumns,
		subNumber, userNumber, activeUntil))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Subscription{}, false, nil
	}
	return sub, err == nil, err
}

func (p *Postgres) ListSubs(ctx context.Context) ([]models.Subscription, error) {
	return p.listSubs(ctx, "SELECT "+subColumns+" FROM subscriptions ORDER BY id")
}

func (p *Postgres) ListSubsByUser(ctx context.Context, userID string) ([]models.Subscription, error) {
	number, valid := numericID(userID, "user_")
	if !valid {
		return []models.Subscription{}, nil
	}
	return p.listSubs(ctx, "SELECT "+subColumns+" FROM subscriptions WHERE user_id = $1 ORDER BY id", number)
}

func (p *Postgres) listSubs(ctx context.Context, query string, args ...any) ([]models.Subscription, error) {
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]models.Subscription, 0)
	for rows.Next() {
		sub, err := scanSub(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, sub)
	}
	return result, rows.Err()
}
