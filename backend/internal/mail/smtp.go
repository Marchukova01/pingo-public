package mail

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"html"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strconv"
	"strings"
	"time"

	"pingo/internal/models"
)

type SMTP struct {
	host     string
	port     string
	username string
	password string
	from     string
	localIP  net.IP
}

func NewSMTP(host, port, username, password, from string) (*SMTP, error) {
	parsed, err := mail.ParseAddress(from)
	if err != nil || parsed.Address != from || strings.ContainsAny(from, "\r\n") {
		return nil, errors.New("SMTP_FROM must be a plain email address")
	}
	number, err := strconv.Atoi(port)
	if host == "" || err != nil || number < 1 || number > 65535 {
		return nil, errors.New("SMTP_HOST and a valid SMTP_PORT are required")
	}
	if (username == "") != (password == "") {
		return nil, errors.New("SMTP_USERNAME and SMTP_PASSWORD must be set together")
	}
	return &SMTP{host: host, port: port, username: username, password: password, from: from}, nil
}

// BindLocalIP selects the network interface used for outbound SMTP traffic.
// This is useful when a VPN routes SMTP ports through a blocked network.
func (s *SMTP) BindLocalIP(address string) error {
	if address == "" {
		return nil
	}
	ip := net.ParseIP(address)
	if ip == nil {
		return errors.New("SMTP_LOCAL_IP must be a valid IP address")
	}
	s.localIP = ip
	return nil
}

func (s *SMTP) SendVerificationCode(ctx context.Context, to, code string) error {
	if len(code) != 6 || strings.IndexFunc(code, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
		return errors.New("verification code must contain six digits")
	}
	return s.send(ctx, to, "Pingo verification code", "Your Pingo verification code: "+code+"\r\nThis code expires in 10 minutes.")
}

func (s *SMTP) SendPasswordResetCode(ctx context.Context, to, code string) error {
	if len(code) != 8 || strings.IndexFunc(code, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
		return errors.New("password reset code must contain eight digits")
	}
	return s.send(ctx, to, "Pingo password reset", "Код для восстановления пароля Pingo: "+code+"\r\nОн действует 10 минут. Если вы не запрашивали сброс пароля, просто проигнорируйте это письмо.")
}

func (s *SMTP) SendEmailChangedNotice(ctx context.Context, to string) error {
	return s.send(ctx, to, "Pingo email address changed", "Адрес электронной почты вашего аккаунта Pingo был изменён или удалён. Если это сделали не вы, смените пароль и обратитесь к команде проекта.")
}

// SendTestMessage checks the same SMTP path used for verification emails.
func (s *SMTP) SendTestMessage(ctx context.Context, to string) error {
	return s.send(ctx, to, "Pingo SMTP test", "This is a test email from Pingo. No action is required.")
}

func (s *SMTP) SendReminder(ctx context.Context, to string, sub models.Subscription, paymentDate string) error {
	return s.sendReminder(ctx, to, "Pingo: напоминание о подписке", sub, paymentDate)
}

// SendDemoReminder sends an unmistakably labelled sample using the real reminder template.
func (s *SMTP) SendDemoReminder(ctx context.Context, to string, sub models.Subscription, paymentDate string) error {
	return s.sendReminder(ctx, to, "Pingo: пример напоминания", sub, paymentDate)
}

func (s *SMTP) sendReminder(ctx context.Context, to, subject string, sub models.Subscription, paymentDate string) error {
	message, err := formatAlternativeMessage(s.from, to, subject, reminderBody(sub, paymentDate), reminderHTML(sub, paymentDate))
	if err != nil {
		return err
	}
	return s.sendRaw(ctx, to, message)
}

func reminderBody(sub models.Subscription, paymentDate string) string {
	name := strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' || r < 32 {
			return ' '
		}
		return r
	}, sub.SubName)
	event := "Срок подписки заканчивается " + paymentDate + ". Если вы продлили её вручную, обновите дату в Pingo."
	if sub.SubAutopayment {
		event = "Ожидается автоматическое списание " + paymentDate + ". Дата рассчитана по сохранённому расписанию."
	}
	body := fmt.Sprintf("Подписка: %s\r\n%s\r\nСумма: %d,%02d ₽\r\n", name, event,
		sub.SubCost/100, sub.SubCost%100)
	if card := maskedCardNumber(sub.SubPaymentMethod); card != "" {
		body += "Карта: " + card + "\r\n"
	}
	return body
}

func maskedCardNumber(method *models.PaymentMethod) string {
	if method == nil {
		return ""
	}
	lastFour := strings.TrimPrefix(method.CardNumber, "****")
	if len(lastFour) != 4 {
		return ""
	}
	for _, digit := range lastFour {
		if digit < '0' || digit > '9' {
			return ""
		}
	}
	return "****" + lastFour
}

func reminderHTML(sub models.Subscription, paymentDate string) string {
	name := strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' || r < 32 {
			return ' '
		}
		return r
	}, sub.SubName)
	date := paymentDate
	if parsed, err := time.Parse("2006-01-02", paymentDate); err == nil {
		date = parsed.Format("02.01.2006")
	}
	label := "Окончание периода"
	badge := "Ручное продление"
	note := "Если вы продлили подписку, обновите дату в Pingo."
	if sub.SubAutopayment {
		label = "Ожидаемое списание"
		badge = "Автоплатёж"
		note = "Дата рассчитана по сохранённому расписанию; Pingo не проверяет списание в банке."
	}
	cardRow := ""
	if card := maskedCardNumber(sub.SubPaymentMethod); card != "" {
		cardRow = fmt.Sprintf(`<tr><td style="padding:12px 0;color:#64748b;border-top:1px solid #e8eef5">Карта</td><td style="padding:12px 0;text-align:right;font-weight:600;border-top:1px solid #e8eef5">%s</td></tr>`, html.EscapeString(card))
	}
	return fmt.Sprintf(`<!doctype html><html lang="ru"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"></head><body style="margin:0;padding:24px 12px;background:#f2f6fc;font-family:Arial,sans-serif;color:#102144"><table role="presentation" cellspacing="0" cellpadding="0" style="width:100%%;max-width:560px;margin:0 auto;border-collapse:collapse"><tr><td style="padding:0 0 16px;font-size:23px;font-weight:700;color:#0c71fe">Pingo</td></tr><tr><td style="background:#ffffff;border:1px solid #e1e9f4;border-top:5px solid #0c71fe;border-radius:12px;padding:28px"><p style="margin:0 0 8px;font-size:13px;font-weight:700;letter-spacing:.04em;color:#0c71fe">%s</p><h1 style="margin:0 0 10px;font-size:25px;line-height:1.25;color:#102144">Напоминание о подписке</h1><p style="margin:0 0 22px;font-size:15px;line-height:1.5;color:#52637d">Информация о ближайшем событии по вашей подписке.</p><table role="presentation" cellspacing="0" cellpadding="0" style="width:100%%;border-collapse:collapse;font-size:15px;color:#102144"><tr><td style="padding:12px 0;color:#64748b;border-top:1px solid #e8eef5">Подписка</td><td style="padding:12px 0;text-align:right;font-weight:700;border-top:1px solid #e8eef5">%s</td></tr><tr><td style="padding:12px 0;color:#64748b;border-top:1px solid #e8eef5">%s</td><td style="padding:12px 0;text-align:right;font-weight:600;border-top:1px solid #e8eef5">%s</td></tr><tr><td style="padding:12px 0;color:#64748b;border-top:1px solid #e8eef5">Сумма</td><td style="padding:12px 0;text-align:right;font-weight:700;border-top:1px solid #e8eef5">%d,%02d ₽</td></tr>%s</table><p style="margin:22px 0 0;padding:14px 16px;background:#eef5ff;border-radius:8px;font-size:13px;line-height:1.5;color:#52637d">%s</p></td></tr><tr><td style="padding:18px 4px;font-size:12px;line-height:1.5;color:#8090a8">Это письмо отправлено по настройкам уведомлений Pingo.</td></tr></table></body></html>`,
		html.EscapeString(badge), html.EscapeString(name), html.EscapeString(label), html.EscapeString(date), sub.SubCost/100, sub.SubCost%100, cardRow, html.EscapeString(note))
}

func (s *SMTP) send(ctx context.Context, to, subject, body string) error {
	return s.sendRaw(ctx, to, formatMessage(s.from, to, subject, body))
}

func (s *SMTP) sendRaw(ctx context.Context, to, message string) error {
	parsed, err := mail.ParseAddress(to)
	if err != nil || parsed.Address != to || strings.ContainsAny(to, "\r\n") {
		return errors.New("recipient must be a plain email address")
	}
	address := net.JoinHostPort(s.host, s.port)
	tlsConfig := &tls.Config{ServerName: s.host, MinVersion: tls.VersionTLS12}
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	if s.localIP != nil {
		dialer.LocalAddr = &net.TCPAddr{IP: s.localIP}
	}
	var conn net.Conn
	if s.port == "465" {
		conn, err = (&tls.Dialer{NetDialer: dialer, Config: tlsConfig}).DialContext(ctx, "tcp", address)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", address)
	}
	if err != nil {
		return fmt.Errorf("connect to SMTP: %w", err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(20 * time.Second)); err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, s.host)
	if err != nil {
		return err
	}
	defer client.Close()
	if s.port != "465" {
		if ok, _ := client.Extension("STARTTLS"); !ok {
			return errors.New("SMTP server does not support STARTTLS")
		}
		if err := client.StartTLS(tlsConfig); err != nil {
			return err
		}
	}
	if s.username != "" {
		if err := client.Auth(smtp.PlainAuth("", s.username, s.password, s.host)); err != nil {
			return err
		}
	}
	if err := client.Mail(s.from); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := writer.Write([]byte(message)); err != nil {
		_ = writer.Close()
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	return client.Quit()
}

func formatMessage(from, to, subject, body string) string {
	var encodedBody strings.Builder
	writer := quotedprintable.NewWriter(&encodedBody)
	_, _ = writer.Write([]byte(body))
	_ = writer.Close()
	return fmt.Sprintf("From: <%s>\r\nTo: <%s>\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n%s\r\n",
		from, to, mime.QEncoding.Encode("utf-8", subject), encodedBody.String())
}

func formatAlternativeMessage(from, to, subject, plain, rich string) (string, error) {
	var body strings.Builder
	multi := multipart.NewWriter(&body)
	for _, part := range []struct{ kind, content string }{{"plain", plain}, {"html", rich}} {
		headers := make(textproto.MIMEHeader)
		headers.Set("Content-Type", "text/"+part.kind+"; charset=UTF-8")
		headers.Set("Content-Transfer-Encoding", "quoted-printable")
		writer, err := multi.CreatePart(headers)
		if err != nil {
			return "", err
		}
		encoded := quotedprintable.NewWriter(writer)
		if _, err := encoded.Write([]byte(part.content)); err != nil {
			return "", err
		}
		if err := encoded.Close(); err != nil {
			return "", err
		}
	}
	if err := multi.Close(); err != nil {
		return "", err
	}
	return fmt.Sprintf("From: <%s>\r\nTo: <%s>\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: multipart/alternative; boundary=%q\r\n\r\n%s",
		from, to, mime.QEncoding.Encode("utf-8", subject), multi.Boundary(), body.String()), nil
}
