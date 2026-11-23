package email

import (
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"log"
	"net"
	"net/mail"
	"net/smtp"
	"os"
	"strconv"
	"strings"
	"time"
)

type Mailer struct {
	Host        string
	Port        int
	Username    string
	Password    string
	Encryption  string
	FromAddress string
	FromName    string
}

func getEnvWithFallback(primary, secondary string) string {
	if val := os.Getenv(primary); val != "" {
		return val
	}
	return os.Getenv(secondary)
}

func NewMailerFromEnv() *Mailer {
	rawPort := getEnvWithFallback("MAIL_PORT", "SMTP_PORT")
	port, _ := strconv.Atoi(rawPort)
	if port <= 0 {
		port = 587
	}

	fromAddr := getEnvWithFallback("MAIL_FROM_ADDRESS", "SMTP_FROM_ADDRESS")
	if fromAddr == "" {
		fromAddr = "noreply@whiteinfobd.com"
	}

	fromName := getEnvWithFallback("MAIL_FROM_NAME", "SMTP_FROM_NAME")
	if fromName == "" {
		fromName = "SMS WhiteInfo"
	}

	return &Mailer{
		Host:        getEnvWithFallback("MAIL_HOST", "SMTP_HOST"),
		Port:        port,
		Username:    getEnvWithFallback("MAIL_USERNAME", "SMTP_USERNAME"),
		Password:    getEnvWithFallback("MAIL_PASSWORD", "SMTP_PASSWORD"),
		Encryption:  strings.ToLower(getEnvWithFallback("MAIL_ENCRYPTION", "SMTP_ENCRYPTION")),
		FromAddress: fromAddr,
		FromName:    fromName,
	}
}

func sanitizeHeaderValue(val string) string {
	val = strings.ReplaceAll(val, "\r", "")
	val = strings.ReplaceAll(val, "\n", "")
	return strings.TrimSpace(val)
}

func generateMessageID(fromAddr string) string {
	domain := "whiteinfobd.com"
	if parts := strings.Split(fromAddr, "@"); len(parts) == 2 && strings.TrimSpace(parts[1]) != "" {
		domain = sanitizeHeaderValue(parts[1])
	}
	var rnd [12]byte
	_, _ = rand.Read(rnd[:])
	return fmt.Sprintf("<%d.%s@%s>", time.Now().UnixNano(), hex.EncodeToString(rnd[:]), domain)
}

// loginAuth implements the SMTP AUTH LOGIN mechanism used by SMTP relays
// that do not advertise or prefer AUTH PLAIN.
type loginAuth struct {
	username string
	password string
}

func (a *loginAuth) Start(_ *smtp.ServerInfo) (string, []byte, error) {
	return "LOGIN", nil, nil
}

func (a *loginAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	prompt := strings.ToLower(strings.TrimSpace(string(fromServer)))
	switch {
	case strings.Contains(prompt, "username"):
		return []byte(a.username), nil
	case strings.Contains(prompt, "password"):
		return []byte(a.password), nil
	default:
		return nil, errors.New("unexpected SMTP LOGIN challenge")
	}
}

func (m *Mailer) authenticateClient(c *smtp.Client) error {
	if m.Username == "" {
		return nil
	}
	if ok, params := c.Extension("AUTH"); ok {
		upper := strings.ToUpper(params)
		if strings.Contains(upper, "PLAIN") {
			if err := c.Auth(smtp.PlainAuth("", m.Username, m.Password, m.Host)); err == nil {
				return nil
			} else if !strings.Contains(upper, "LOGIN") {
				return err
			}
		}
		if strings.Contains(upper, "LOGIN") {
			return c.Auth(&loginAuth{username: m.Username, password: m.Password})
		}
	}
	return c.Auth(smtp.PlainAuth("", m.Username, m.Password, m.Host))
}

func (m *Mailer) buildMessage(to, subject, bodyHTML string) string {
	cleanTo := sanitizeHeaderValue(to)
	cleanSubject := sanitizeHeaderValue(subject)
	cleanFromAddr := sanitizeHeaderValue(m.FromAddress)
	cleanFromName := sanitizeHeaderValue(m.FromName)

	fromHeader := cleanFromAddr
	if cleanFromName != "" {
		fromHeader = (&mail.Address{Name: cleanFromName, Address: cleanFromAddr}).String()
	}

	var msg strings.Builder
	msg.WriteString("From: " + fromHeader + "\r\n")
	msg.WriteString("To: " + cleanTo + "\r\n")
	msg.WriteString("Subject: " + cleanSubject + "\r\n")
	msg.WriteString("Date: " + time.Now().Format(time.RFC1123Z) + "\r\n")
	msg.WriteString("Message-ID: " + generateMessageID(cleanFromAddr) + "\r\n")
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	msg.WriteString("\r\n")
	msg.WriteString(bodyHTML)
	return msg.String()
}

func (m *Mailer) SendMail(to, subject, bodyHTML string) error {
	if strings.TrimSpace(m.Host) == "" {
		// Log mailer fallback matching Laravel MAIL_MAILER=log (Item 5)
		log.Printf("[MAIL LOG] (SMTP unconfigured, log mailer fallback) To: %s | Subject: %s", to, subject)
		return nil
	}

	cleanTo := sanitizeHeaderValue(to)
	cleanFromAddr := sanitizeHeaderValue(m.FromAddress)
	if cleanFromAddr == "" {
		cleanFromAddr = "noreply@whiteinfobd.com"
	}
	rawMsg := m.buildMessage(cleanTo, subject, bodyHTML)

	addr := net.JoinHostPort(m.Host, strconv.Itoa(m.Port))
	enc := strings.ToLower(strings.TrimSpace(m.Encryption))

	// SSL / TLS direct connection (port 465 or ssl)
	if enc == "ssl" || m.Port == 465 {
		dialer := &net.Dialer{Timeout: 12 * time.Second}
		tlsConfig := &tls.Config{
			ServerName: m.Host,
			MinVersion: tls.VersionTLS12,
		}
		conn, err := tls.DialWithDialer(dialer, "tcp", addr, tlsConfig)
		if err != nil {
			return fmt.Errorf("failed to establish SSL connection to %s: %w", addr, err)
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(20 * time.Second))

		c, err := smtp.NewClient(conn, m.Host)
		if err != nil {
			return err
		}
		defer c.Quit()

		if err := m.authenticateClient(c); err != nil {
			return fmt.Errorf("SMTP authentication failed: %w", err)
		}
		if err := c.Mail(cleanFromAddr); err != nil {
			return fmt.Errorf("SMTP MAIL FROM rejected: %w", err)
		}
		if err := c.Rcpt(cleanTo); err != nil {
			return fmt.Errorf("SMTP RCPT TO rejected: %w", err)
		}

		w, err := c.Data()
		if err != nil {
			return err
		}
		if _, err := w.Write([]byte(rawMsg)); err != nil {
			return err
		}
		return w.Close()
	}

	// Plain or STARTTLS (port 25 / 587 / 2525)
	conn, err := net.DialTimeout("tcp", addr, 12*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to SMTP server %s: %w", addr, err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(20 * time.Second))

	c, err := smtp.NewClient(conn, m.Host)
	if err != nil {
		return err
	}
	defer c.Quit()

	if enc == "tls" || enc == "starttls" || (enc == "" && m.Port == 587) {
		if ok, _ := c.Extension("STARTTLS"); ok {
			tlsConfig := &tls.Config{
				ServerName: m.Host,
				MinVersion: tls.VersionTLS12,
			}
			if err := c.StartTLS(tlsConfig); err != nil {
				return fmt.Errorf("failed to start TLS with %s: %w", addr, err)
			}
		}
	}

	if err := m.authenticateClient(c); err != nil {
		return fmt.Errorf("SMTP authentication failed: %w", err)
	}
	if err := c.Mail(cleanFromAddr); err != nil {
		return fmt.Errorf("SMTP MAIL FROM rejected: %w", err)
	}
	if err := c.Rcpt(cleanTo); err != nil {
		return fmt.Errorf("SMTP RCPT TO rejected: %w", err)
	}

	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write([]byte(rawMsg)); err != nil {
		return err
	}
	return w.Close()
}

// Send sends an email with plain text or HTML body, falling back to log when SMTP is unconfigured.
func (m *Mailer) Send(to, subject, body string) error {
	return m.SendMail(to, subject, body)
}

// BuildOtpEmailHTML renders the HTML OTP verification email matching Laravel's
// resources/views/emails/send-otp.blade.php template.
func BuildOtpEmailHTML(otp string, expiryMinutes int) string {
	safeOtp := html.EscapeString(strings.TrimSpace(otp))
	year := time.Now().Year()
	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Verification Code</title>
</head>
<body style="font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;background-color:#f4f7f6;margin:0;padding:0;color:#333333;">
    <div style="max-width:520px;margin:40px auto;background:#ffffff;border-radius:12px;overflow:hidden;box-shadow:0 4px 15px rgba(0,0,0,0.05);border:1px solid #e5e7eb;">
        <div style="background-color:#0f766e;padding:30px 20px;text-align:center;color:#ffffff;">
            <h1 style="margin:0;font-size:22px;font-weight:700;letter-spacing:0.5px;">Email Verification</h1>
        </div>
        <div style="padding:35px 30px;text-align:center;">
            <p style="font-size:15px;line-height:1.6;color:#4b5563;margin:0 0 20px;">Hello,</p>
            <p style="font-size:15px;line-height:1.6;color:#4b5563;margin:0 0 20px;">Thank you for signing up with <strong>SMS WhiteInfo</strong>. Please use the verification code below to verify your email address:</p>
            <div style="background:#f0fdfa;border:2px dashed #0d9488;border-radius:10px;padding:16px 24px;display:inline-block;margin:15px 0 25px;">
                <span style="font-family:'Courier New',Courier,monospace;font-size:32px;font-weight:800;letter-spacing:8px;color:#0f766e;">%s</span>
            </div>
            <p style="font-size:13px;line-height:1.6;color:#6b7280;margin:0;">This code is valid for <strong>%d minutes</strong>. If you did not request this verification, please ignore this email.</p>
        </div>
        <div style="background-color:#f9fafb;padding:20px;text-align:center;font-size:12px;color:#9ca3af;border-top:1px solid #f3f4f6;">
            &copy; %d SMS WhiteInfo. All rights reserved.
        </div>
    </div>
</body>
</html>`, safeOtp, expiryMinutes, year)
}
