package mail

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	stdmail "net/mail"
	"strings"
	"testing"

	"pingo/internal/models"
)

func TestReminderBodyIncludesOnlyMaskedCardDigits(t *testing.T) {
	tests := []struct {
		name      string
		method    *models.PaymentMethod
		wantCard  string
		forbidden string
	}{
		{name: "last four digits", method: &models.PaymentMethod{CardNumber: "1234"}, wantCard: "Карта: ****1234\r\n"},
		{name: "already masked", method: &models.PaymentMethod{CardNumber: "****5678"}, wantCard: "Карта: ****5678\r\n"},
		{name: "no payment method"},
		{name: "full number in legacy data", method: &models.PaymentMethod{CardNumber: "1234567812345678"}, forbidden: "1234567812345678"},
		{name: "invalid legacy data", method: &models.PaymentMethod{CardNumber: "****12\r\nBcc: other@example.com"}, forbidden: "Bcc:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := reminderBody(models.Subscription{
				SubName: "Music", SubCost: 19900, SubCurrency: "RUB", SubPaymentMethod: tt.method,
			}, "2026-12-10")
			if !strings.Contains(body, "Подписка: Music\r\n") || !strings.Contains(body, "Сумма: 199,00 ₽\r\n") {
				t.Fatalf("missing reminder details: %q", body)
			}
			if tt.wantCard == "" && strings.Contains(body, "Карта:") {
				t.Fatalf("unexpected card line: %q", body)
			}
			if tt.wantCard != "" && !strings.Contains(body, tt.wantCard) {
				t.Fatalf("missing masked card %q: %q", tt.wantCard, body)
			}
			if tt.forbidden != "" && strings.Contains(body, tt.forbidden) {
				t.Fatalf("sensitive card data leaked: %q", body)
			}
		})
	}
}

func TestReminderBodyUsesRussianPaymentMessage(t *testing.T) {
	sub := models.Subscription{SubName: "Музыка", SubCost: 19900}
	manual := reminderBody(sub, "2026-12-10")
	if !strings.Contains(manual, "Срок подписки заканчивается 2026-12-10") || !strings.Contains(manual, "обновите дату в Pingo") {
		t.Fatalf("manual reminder is incorrect: %q", manual)
	}
	sub.SubAutopayment = true
	automatic := reminderBody(sub, "2026-12-10")
	if !strings.Contains(automatic, "Ожидается автоматическое списание 2026-12-10") || strings.Contains(automatic, "обновите дату") {
		t.Fatalf("automatic reminder is incorrect: %q", automatic)
	}
}

func TestRussianSubjectIsEncodedForEmail(t *testing.T) {
	subject := "Pingo: напоминание о подписке"
	body := "Подписка: Музыка\r\nКарта: ****1234\r\n"
	raw := formatMessage("sender@example.com", "receiver@example.com", subject, body)
	message, err := stdmail.ReadMessage(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := new(mime.WordDecoder).DecodeHeader(message.Header.Get("Subject"))
	if err != nil || decoded != subject {
		t.Fatalf("decoded subject = %q, err = %v", decoded, err)
	}
	if strings.Contains(message.Header.Get("Subject"), "напоминание") {
		t.Fatalf("non-ASCII subject was not encoded: %q", message.Header.Get("Subject"))
	}
	if got := message.Header.Get("Content-Transfer-Encoding"); got != "quoted-printable" {
		t.Fatalf("transfer encoding = %q", got)
	}
	decodedBody, err := io.ReadAll(quotedprintable.NewReader(message.Body))
	if err != nil || string(decodedBody) != body+"\r\n" {
		t.Fatalf("decoded body = %q, err = %v", decodedBody, err)
	}
}

func TestReminderEmailHasReadableTextAndEscapedHTML(t *testing.T) {
	sub := models.Subscription{
		SubName:          "Музыка <script>alert(1)</script>",
		SubCost:          39900,
		SubAutopayment:   true,
		SubPaymentMethod: &models.PaymentMethod{CardNumber: "****4242"},
	}
	raw, err := formatAlternativeMessage("sender@example.com", "receiver@example.com", "Pingo: напоминание о подписке", reminderBody(sub, "2026-12-15"), reminderHTML(sub, "2026-12-15"))
	if err != nil {
		t.Fatal(err)
	}
	message, err := stdmail.ReadMessage(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	decodedSubject, err := new(mime.WordDecoder).DecodeHeader(message.Header.Get("Subject"))
	if err != nil || decodedSubject != "Pingo: напоминание о подписке" {
		t.Fatalf("subject = %q, err = %v", decodedSubject, err)
	}
	_, params, err := mime.ParseMediaType(message.Header.Get("Content-Type"))
	if err != nil {
		t.Fatal(err)
	}
	reader := multipart.NewReader(message.Body, params["boundary"])
	for index, kind := range []string{"text/plain", "text/html"} {
		part, err := reader.NextPart()
		if err != nil {
			t.Fatal(err)
		}
		if got, _, _ := mime.ParseMediaType(part.Header.Get("Content-Type")); got != kind {
			t.Fatalf("part %d type = %q", index, got)
		}
		decoded, err := io.ReadAll(quotedprintable.NewReader(part))
		if err != nil {
			t.Fatal(err)
		}
		body := string(decoded)
		if !strings.Contains(body, "****4242") || !strings.Contains(body, "399,00 ₽") {
			t.Fatalf("part %d missing reminder details", index)
		}
		if kind == "text/html" && (strings.Contains(body, "<script>") || !strings.Contains(body, "&lt;script&gt;")) {
			t.Fatal("subscription name was not escaped in HTML")
		}
	}
}

func TestReminderHTMLManualWithoutCard(t *testing.T) {
	body := reminderHTML(models.Subscription{SubName: "Кино", SubCost: 29900}, "2026-12-15")
	if !strings.Contains(body, "Ручное продление") || !strings.Contains(body, "Окончание периода") || strings.Contains(body, ">Карта<") {
		t.Fatal("manual reminder has incorrect details")
	}
}

func TestSMTPRejectsPlaintextServer(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	serverDone := make(chan struct{})
	go func() {
		defer close(serverDone)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = fmt.Fprint(conn, "220 localhost ESMTP\r\n")
		reader := bufio.NewReader(conn)
		_, _ = reader.ReadString('\n')
		_, _ = fmt.Fprint(conn, "250 localhost\r\n")
	}()
	port := fmt.Sprint(listener.Addr().(*net.TCPAddr).Port)
	sender, err := NewSMTP("127.0.0.1", port, "", "", "sender@example.com")
	if err != nil {
		t.Fatal(err)
	}
	err = sender.SendVerificationCode(context.Background(), "receiver@example.com", "123456")
	if err == nil || !strings.Contains(err.Error(), "STARTTLS") {
		t.Fatalf("plaintext server should be rejected, got %v", err)
	}
	<-serverDone
}

func TestSMTPRejectsHeaderInjection(t *testing.T) {
	sender, err := NewSMTP("smtp.example.com", "465", "", "", "sender@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if err := sender.SendTestMessage(context.Background(), "receiver@example.com\r\nBcc: other@example.com"); err == nil {
		t.Fatal("accepted recipient header injection")
	}
	if err := sender.SendVerificationCode(context.Background(), "receiver@example.com", "123\r\n"); err == nil {
		t.Fatal("accepted invalid verification code")
	}
}

func TestSMTPBindLocalIP(t *testing.T) {
	sender, err := NewSMTP("smtp.example.com", "465", "", "", "sender@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if err := sender.BindLocalIP("not-an-ip"); err == nil {
		t.Fatal("accepted an invalid local IP")
	}
	if err := sender.BindLocalIP("10.0.0.2"); err != nil || !sender.localIP.Equal(net.ParseIP("10.0.0.2")) {
		t.Fatalf("bind local IP: %v", err)
	}
}
