package httpapi

import (
	"bytes"
	stdctx "context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"

	"smswhiteinfo/customer-api/internal/batch"
	"smswhiteinfo/customer-api/internal/crypto"
	"smswhiteinfo/customer-api/internal/email"
	"smswhiteinfo/customer-api/internal/sms"
	"smswhiteinfo/customer-api/internal/sms/drivers"
)

const (
	otpExpiryMinutes    = 10
	otpCooldownSeconds  = 60
	otpMaxAttempts      = 5
	otpMaxHourlyResends = 5
)

// ensureOtpSchema makes sure verification_otps has the token column on older
// PostgreSQL imports (schema_pgsql.sql omitted token) so otpVerify succeeds on
// both MySQL and PostgreSQL.
func (server *Server) ensureOtpSchema() {
	if server.db == nil {
		return
	}
	if server.config.DBDriver == "pg_compat" {
		_, _ = server.db.Exec("ALTER TABLE verification_otps ADD COLUMN IF NOT EXISTS token VARCHAR(64) NULL")
	} else {
		var count int
		if err := server.db.QueryRow(
			"SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'verification_otps' AND COLUMN_NAME = 'token'",
		).Scan(&count); err == nil && count == 0 {
			_, _ = server.db.Exec("ALTER TABLE verification_otps ADD COLUMN token VARCHAR(64) NULL")
		}
	}
}

// otpRequest accepts both the SPA payload (channel/email/phone/otp) and the
// existing JSON payload (identifier/type/code).
type otpRequest struct {
	Identifier string `json:"identifier"`
	Type       string `json:"type"`
	Channel    string `json:"channel"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Code       string `json:"code"`
	Otp        string `json:"otp"`
}

func (request otpRequest) target() (identifier string, targetType string) {
	targetType = strings.ToLower(strings.TrimSpace(request.Type))
	if targetType == "" {
		targetType = strings.ToLower(strings.TrimSpace(request.Channel))
	}
	if targetType != "email" {
		targetType = "sms"
	}

	identifier = request.Identifier
	if identifier == "" && targetType == "email" {
		identifier = request.Email
	}
	if identifier == "" && targetType == "sms" {
		identifier = request.Phone
	}

	return identifier, targetType
}

func (request otpRequest) code() string {
	if request.Code != "" {
		return request.Code
	}

	return request.Otp
}

func normalizeOtpIdentifier(identifier, targetType string) (string, bool) {
	identifier = strings.TrimSpace(identifier)
	if identifier == "" {
		return "", false
	}

	if targetType == "email" {
		identifier = strings.ToLower(identifier)
		if !isValidEmail(identifier) {
			return "", false
		}

		return identifier, true
	}

	normalized, ok := batch.FormatByRegex(identifier)
	if !ok {
		return "", false
	}

	return normalized, true
}

// hasValidSession reports whether the request carries a valid customer token.
// OTP sending stays available to signed-in users (used for email/phone changes),
// while anonymous signup OTPs enforce the "already registered" rules from the old flow.
func (server *Server) hasValidSession(context fiber.Ctx) bool {
	rawToken := ""
	if authorization := context.Get(fiber.HeaderAuthorization); strings.HasPrefix(authorization, "Bearer ") {
		rawToken = strings.TrimPrefix(authorization, "Bearer ")
	} else if cookie := context.Cookies("customer_token"); cookie != "" {
		rawToken = cookie
	}
	if rawToken == "" {
		return false
	}

	_, err := server.tokens.Parse(rawToken)

	return err == nil
}

func (server *Server) identifierIsRegistered(identifier, targetType string) bool {
	var count int
	if targetType == "email" {
		_ = server.db.QueryRow(
			"SELECT COUNT(*) FROM users WHERE email = ? AND deleted_at IS NULL",
			identifier,
		).Scan(&count)

		return count > 0
	}

	variants := phoneVariants(identifier)
	marks := make([]string, len(variants))
	args := make([]any, 0, len(variants))
	for i, variant := range variants {
		marks[i] = "?"
		args = append(args, variant)
	}
	query := "SELECT COUNT(*) FROM users WHERE deleted_at IS NULL AND phone IN (" + strings.Join(marks, ",") + ")"
	_ = server.db.QueryRow(query, args...).Scan(&count)

	return count > 0
}

func (server *Server) otpSend(context fiber.Ctx) error {
	var request otpRequest
	if err := json.Unmarshal(context.Body(), &request); err != nil {
		return context.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"message": "Identifier is required.",
		})
	}

	identifier, targetType := request.target()
	normalized, ok := normalizeOtpIdentifier(identifier, targetType)
	if !ok {
		message := "Invalid mobile number. Please enter a valid Bangladesh mobile number."
		if targetType == "email" {
			message = "Invalid email address provided."
		}

		return context.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"message": message,
		})
	}
	identifier = normalized

	if !server.hasValidSession(context) && server.identifierIsRegistered(identifier, targetType) {
		message := "This mobile number is already registered."
		if targetType == "email" {
			message = "This email address is already registered."
		}

		return context.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"message": message,
		})
	}

	// 60-second cooldown, based on the most recent code for this identifier.
	var lastSent sql.NullTime
	err := server.db.QueryRow(
		"SELECT last_sent_at FROM verification_otps WHERE identifier = ? AND type = ? ORDER BY id DESC LIMIT 1",
		identifier, targetType,
	).Scan(&lastSent)
	if err == nil && lastSent.Valid {
		if elapsed := time.Since(lastSent.Time); elapsed >= 0 && elapsed < otpCooldownSeconds*time.Second {
			remaining := int((otpCooldownSeconds*time.Second - elapsed).Seconds()) + 1
			if remaining < 1 {
				remaining = 1
			}

			return context.Status(http.StatusTooManyRequests).JSON(fiber.Map{
				"success":          false,
				"message":          fmt.Sprintf("Please wait %d seconds before requesting a new code.", remaining),
				"cooldown_seconds": remaining,
			})
		}
	}

	// Maximum five resends per identifier per hour (portable across MySQL & PostgreSQL).
	var hourlyCount int
	oneHourAgo := time.Now().Add(-1 * time.Hour)
	_ = server.db.QueryRow(
		"SELECT COUNT(*) FROM verification_otps WHERE identifier = ? AND type = ? AND created_at >= ?",
		identifier, targetType, oneHourAgo,
	).Scan(&hourlyCount)
	if hourlyCount >= otpMaxHourlyResends {
		return context.Status(http.StatusTooManyRequests).JSON(fiber.Map{
			"success":          false,
			"message":          "Too many requests. Please try again in an hour.",
			"cooldown_seconds": 3600,
		})
	}

	code, err := generateOTP()
	if err != nil {
		return context.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to generate OTP.",
		})
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(code), 12)
	if err != nil {
		return context.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to generate OTP.",
		})
	}

	now := time.Now()
	expiresAt := now.Add(otpExpiryMinutes * time.Minute)
	insertRes, err := server.db.Exec(`
		INSERT INTO verification_otps (identifier, type, otp_hash, attempts, last_sent_at, expires_at, created_at, updated_at)
		VALUES (?, ?, ?, 0, ?, ?, ?, ?)
	`, identifier, targetType, string(hash), now, expiresAt, now, now)
	if err != nil {
		return databaseError(context, err)
	}
	insertedID, _ := insertRes.LastInsertId()

	var deliveryErr error
	if targetType == "sms" {
		deliveryErr = server.dispatchSignupSMSOTP(identifier, code)
	} else {
		deliveryErr = server.dispatchSignupEmailOTP(identifier, code)
	}

	if deliveryErr != nil {
		// Remove the undelivered OTP row so the customer is not locked into a 60s cooldown.
		if insertedID > 0 {
			_, _ = server.db.Exec("DELETE FROM verification_otps WHERE id = ?", insertedID)
		}
		log.Printf("[OTP %s] All configured gateways failed for %s: %v", strings.ToUpper(targetType), identifier, deliveryErr)
		failMsg := "Failed to deliver SMS verification code through all configured SMS routes. Please try again later."
		if targetType == "email" {
			failMsg = "Failed to deliver verification email through all configured mail servers. Please try again later."
		}
		return context.Status(http.StatusBadGateway).JSON(fiber.Map{
			"success": false,
			"message": failMsg,
		})
	}

	message := "Verification code sent to your mobile number via SMS."
	if targetType == "email" {
		message = "Verification code sent to your email."
	}

	return context.JSON(fiber.Map{
		"success":          true,
		"message":          message,
		"cooldown_seconds": otpCooldownSeconds,
	})
}

func (server *Server) otpVerify(context fiber.Ctx) error {
	var request otpRequest
	if err := json.Unmarshal(context.Body(), &request); err != nil {
		return context.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"message": "Identifier and code are required.",
		})
	}

	identifier, targetType := request.target()
	normalized, ok := normalizeOtpIdentifier(identifier, targetType)
	if !ok {
		return context.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"message": "Invalid identifier.",
		})
	}
	identifier = normalized

	code := strings.TrimSpace(request.code())
	if code == "" {
		return context.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"message": "Identifier and code are required.",
		})
	}

	var id int64
	var otpHash string
	var attempts int
	var expiresAt time.Time
	err := server.db.QueryRow(`
		SELECT id, otp_hash, attempts, expires_at
		FROM verification_otps
		WHERE identifier = ? AND type = ?
		ORDER BY id DESC
		LIMIT 1
	`, identifier, targetType).Scan(&id, &otpHash, &attempts, &expiresAt)
	if err == sql.ErrNoRows {
		subject := "phone number"
		if targetType == "email" {
			subject = "email"
		}

		return context.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"message": "No verification code requested for this " + subject + ".",
		})
	}
	if err != nil {
		return databaseError(context, err)
	}

	if time.Now().After(expiresAt) {
		return context.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"message": "Verification code has expired. Please request a new code.",
		})
	}

	if attempts >= otpMaxAttempts {
		return context.Status(http.StatusTooManyRequests).JSON(fiber.Map{
			"success": false,
			"message": "Too many failed attempts. Please request a new verification code.",
		})
	}

	if bcrypt.CompareHashAndPassword([]byte(otpHash), []byte(code)) != nil {
		_, _ = server.db.Exec("UPDATE verification_otps SET attempts = attempts + 1, updated_at = NOW() WHERE id = ?", id)
		remaining := otpMaxAttempts - (attempts + 1)
		message := "Too many failed attempts. Please request a new verification code."
		if remaining > 0 {
			message = fmt.Sprintf("Incorrect code. %d attempts remaining.", remaining)
		}

		return context.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{
			"success": false,
			"message": message,
		})
	}

	token, err := randomToken(60)
	if err != nil {
		return context.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Unable to verify code.",
		})
	}

	if _, err := server.db.Exec(
		"UPDATE verification_otps SET verified_at = NOW(), token = ?, updated_at = NOW() WHERE id = ?",
		token, id,
	); err != nil {
		return databaseError(context, err)
	}

	label := "Sms"
	if targetType == "email" {
		label = "Email"
	}

	return context.JSON(fiber.Map{
		"success": true,
		"message": label + " verified successfully.",
		"token":   token,
	})
}

// isOTPVerified mirrors OtpVerificationService::isVerified(): the proof token must
// belong to a row verified in the last two hours.
func (server *Server) isOTPVerified(identifier, targetType, token string) bool {
	if token == "" {
		return false
	}

	normalized, ok := normalizeOtpIdentifier(identifier, targetType)
	if !ok {
		return false
	}

	var exists int
	twoHoursAgo := time.Now().Add(-2 * time.Hour)
	err := server.db.QueryRow(`
		SELECT COUNT(*) FROM verification_otps
		WHERE identifier = ? AND type = ? AND token = ? AND verified_at IS NOT NULL
		  AND verified_at >= ?
	`, normalized, targetType, token, twoHoursAgo).Scan(&exists)

	return err == nil && exists > 0
}

// dispatchSignupEmailOTP sends the verification email trying all active
// email_gateways in priority order with automatic failover, then falls back to
// the .env SMTP mailer if configured. Mirrors Laravel OtpVerificationService.
func (server *Server) dispatchSignupEmailOTP(recipient, code string) error {
	subject := fmt.Sprintf("Your Verification Code: %s", code)
	bodyHTML := email.BuildOtpEmailHTML(code, otpExpiryMinutes)
	bodyText := fmt.Sprintf("Your SMS WhiteInfo verification code is: %s. Valid for %d minutes.", code, otpExpiryMinutes)

	return server.dispatchEmailWithFailover(recipient, subject, bodyHTML, bodyText, "otp")
}

func (server *Server) dispatchEmailWithFailover(recipient, subject, bodyHTML, bodyText, emailType string) error {
	enc, _ := crypto.NewLaravelEncrypter(os.Getenv("APP_KEY"))

	var errs []string
	attemptedDBGateway := false

	rows, err := server.db.Query(`
		SELECT id, COALESCE(name, ''), COALESCE(host, ''), COALESCE(port, 587),
		       COALESCE(username, ''), COALESCE(password, ''), COALESCE(encryption, 'tls'),
		       COALESCE(from_address, ''), COALESCE(from_name, ''), COALESCE(priority, 1)
		FROM email_gateways
		WHERE is_active = true
		ORDER BY priority ASC, id ASC
	`)
	if err == nil {
		type emailGwRow struct {
			id          int64
			name        string
			host        string
			port        int
			username    string
			password    string
			encryption  string
			fromAddress string
			fromName    string
			priority    int
		}
		var gateways []emailGwRow
		for rows.Next() {
			var g emailGwRow
			if rows.Scan(&g.id, &g.name, &g.host, &g.port, &g.username, &g.password, &g.encryption, &g.fromAddress, &g.fromName, &g.priority) == nil {
				gateways = append(gateways, g)
			}
		}
		rows.Close()

		for _, gw := range gateways {
			if strings.TrimSpace(gw.host) == "" {
				continue
			}
			attemptedDBGateway = true

			plainPassword, decErr := enc.DecryptStringOrPlaintext(gw.password)
			if decErr != nil {
				errMsg := fmt.Sprintf("gateway [%s] password decryption failed: %v", gw.name, decErr)
				log.Printf("[OTP EMAIL] %s", errMsg)
				errs = append(errs, errMsg)
				server.logEmailAttempt(recipient, gw.fromAddress, gw.fromName, subject, emailType, bodyHTML, bodyText, &gw.id, gw.name, "smtp", "failed", errMsg)
				continue
			}

			fromAddr := strings.TrimSpace(gw.fromAddress)
			if fromAddr == "" && server.mailer != nil {
				fromAddr = server.mailer.FromAddress
			}
			if fromAddr == "" {
				fromAddr = "noreply@whiteinfobd.com"
			}
			fromName := strings.TrimSpace(gw.fromName)
			if fromName == "" && server.mailer != nil {
				fromName = server.mailer.FromName
			}
			if fromName == "" {
				fromName = "SMS WhiteInfo"
			}

			gwMailer := &email.Mailer{
				Host:        strings.TrimSpace(gw.host),
				Port:        gw.port,
				Username:    strings.TrimSpace(gw.username),
				Password:    plainPassword,
				Encryption:  strings.ToLower(strings.TrimSpace(gw.encryption)),
				FromAddress: fromAddr,
				FromName:    fromName,
			}

			if sendErr := gwMailer.SendMail(recipient, subject, bodyHTML); sendErr != nil {
				errMsg := fmt.Sprintf("gateway [%s] (priority %d, %s:%d) failed: %v", gw.name, gw.priority, gw.host, gw.port, sendErr)
				log.Printf("[OTP EMAIL] %s — attempting next gateway", errMsg)
				errs = append(errs, errMsg)
				server.logEmailAttempt(recipient, fromAddr, fromName, subject, emailType, bodyHTML, bodyText, &gw.id, gw.name, "smtp", "failed", sendErr.Error())
				continue
			}

			log.Printf("[OTP EMAIL] Delivered successfully via gateway [%s] (priority %d) to %s", gw.name, gw.priority, recipient)
			server.logEmailAttempt(recipient, fromAddr, fromName, subject, emailType, bodyHTML, bodyText, &gw.id, gw.name, "smtp", "sent", "")
			return nil
		}
	} else {
		log.Printf("[OTP EMAIL] Could not query email_gateways: %v", err)
	}

	// Fallback to .env configured SMTP mailer if present.
	if server.mailer != nil && strings.TrimSpace(server.mailer.Host) != "" {
		if sendErr := server.mailer.SendMail(recipient, subject, bodyHTML); sendErr == nil {
			log.Printf("[OTP EMAIL] Delivered via default system SMTP (%s:%d) to %s", server.mailer.Host, server.mailer.Port, recipient)
			server.logEmailAttempt(recipient, server.mailer.FromAddress, server.mailer.FromName, subject, emailType, bodyHTML, bodyText, nil, "default", "smtp", "sent", "")
			return nil
		} else {
			errMsg := fmt.Sprintf("default mailer (%s:%d) failed: %v", server.mailer.Host, server.mailer.Port, sendErr)
			log.Printf("[OTP EMAIL] %s", errMsg)
			errs = append(errs, errMsg)
			server.logEmailAttempt(recipient, server.mailer.FromAddress, server.mailer.FromName, subject, emailType, bodyHTML, bodyText, nil, "default", "smtp", "failed", sendErr.Error())
		}
	} else if !attemptedDBGateway && strings.EqualFold(server.config.Environment, "testing") {
		log.Printf("[OTP EMAIL] Testing fallback (no SMTP configured) for %s", recipient)
		return nil
	}

	if len(errs) == 0 {
		return errors.New("no active email gateway configured")
	}
	return errors.New(strings.Join(errs, "; "))
}

func (server *Server) logEmailAttempt(
	recipient, senderEmail, senderName, subject, emailType, bodyHTML, bodyText string,
	gatewayID *int64, gatewayName, mailerName, status, errorMsg string,
) {
	if server.db == nil {
		return
	}
	var errVal any
	if errorMsg != "" {
		errVal = errorMsg
	}
	var sentAt any
	if status == "sent" {
		sentAt = time.Now()
	}
	_, _ = server.db.Exec(`
		INSERT INTO email_logs
			(recipient_email, sender_email, sender_name, subject, type, body_html, body_text,
			 gateway_id, gateway_name, mailer, status, error_message, sent_at, created_at, updated_at)
		VALUES (?, NULLIF(?, ''), NULLIF(?, ''), ?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?, NOW(), NOW())
	`, recipient, senderEmail, senderName, subject, emailType, bodyHTML, bodyText,
		gatewayID, gatewayName, mailerName, status, errVal, sentAt)
}

// dispatchSignupSMSOTP sends the SMS OTP trying signup_register_gateways first,
// then all enabled OTP SMS gateways in priority order, confirming real delivery.
func (server *Server) dispatchSignupSMSOTP(phone, code string) error {
	var errs []string

	// Stage 1: Try configured HTTP signup register gateways in priority order.
	if ok, gwErrs := server.dispatchViaSignupGateways(phone, code); ok {
		return nil
	} else {
		errs = append(errs, gwErrs...)
	}

	// Stage 2: Failover to enabled OTP SMS gateways in priority order.
	rows, err := server.db.Query(`
		SELECT id, COALESCE(name, ''), COALESCE(driver, ''), COALESCE(credentials, ''), COALESCE(priority, 1)
		FROM gateways
		WHERE is_enabled = true AND is_otp_enabled = true AND deleted_at IS NULL
		ORDER BY priority ASC, id ASC
	`)
	if err != nil {
		errs = append(errs, fmt.Sprintf("failed querying OTP gateways: %v", err))
		return errors.New(strings.Join(errs, "; "))
	}

	type smsGwRow struct {
		id       int64
		name     string
		driver   string
		creds    string
		priority int
	}
	var gateways []smsGwRow
	for rows.Next() {
		var g smsGwRow
		if rows.Scan(&g.id, &g.name, &g.driver, &g.creds, &g.priority) == nil {
			gateways = append(gateways, g)
		}
	}
	rows.Close()

	enc, encErr := crypto.NewLaravelEncrypter(os.Getenv("APP_KEY"))
	body := fmt.Sprintf("Your SMS WhiteInfo verification code is: %s. Valid for %d minutes.", code, otpExpiryMinutes)

	for _, gw := range gateways {
		if gw.driver == "" {
			continue
		}
		var creds map[string]any
		if strings.TrimSpace(gw.creds) != "" {
			if encErr != nil {
				errs = append(errs, fmt.Sprintf("gateway [%s] APP_KEY unavailable: %v", gw.name, encErr))
				continue
			}
			var decErr error
			creds, decErr = enc.DecryptArray(gw.creds)
			if decErr != nil {
				errMsg := fmt.Sprintf("gateway [%s] credentials decrypt failed: %v", gw.name, decErr)
				log.Printf("[OTP SMS] %s", errMsg)
				errs = append(errs, errMsg)
				continue
			}
		} else {
			creds = map[string]any{}
		}

		drv, drvErr := drivers.CreateDriver(gw.driver, creds)
		if drvErr != nil {
			errMsg := fmt.Sprintf("gateway [%s] driver [%s] init failed: %v", gw.name, gw.driver, drvErr)
			log.Printf("[OTP SMS] %s", errMsg)
			errs = append(errs, errMsg)
			continue
		}

		senderID := firstNonEmptyCredential(creds, "cli", "bill_msisdn", "default_sender_id", "sender_id", "from")
		message := sms.SmsRequest{
			To:   phone,
			Body: body,
			From: senderID,
		}

		ctx, cancel := stdctx.WithTimeout(stdctx.Background(), 15*time.Second)
		resp, sendErr := drv.Send(ctx, message)
		cancel()

		if sendErr != nil {
			errMsg := fmt.Sprintf("gateway [%s] (%s) send error: %v", gw.name, gw.driver, sendErr)
			log.Printf("[OTP SMS] %s — attempting next gateway", errMsg)
			errs = append(errs, errMsg)
			continue
		}
		if !resp.Successful {
			errMsg := fmt.Sprintf("gateway [%s] (%s) rejected SMS: %s", gw.name, gw.driver, resp.ErrorMessage)
			log.Printf("[OTP SMS] %s — attempting next gateway", errMsg)
			errs = append(errs, errMsg)
			continue
		}

		msgID := ""
		if resp.GatewayMessageId != nil {
			msgID = *resp.GatewayMessageId
		}
		log.Printf("[OTP SMS] Delivered successfully via gateway [%s] (priority %d, driver %s, msg_id=%s) to %s", gw.name, gw.priority, gw.driver, msgID, phone)
		return nil
	}

	if len(errs) == 0 && strings.EqualFold(server.config.Environment, "testing") {
		return nil
	}
	if len(errs) == 0 {
		return errors.New("no active SMS OTP gateway configured")
	}
	return errors.New(strings.Join(errs, "; "))
}

func firstNonEmptyCredential(creds map[string]any, keys ...string) string {
	for _, k := range keys {
		if raw, ok := creds[k]; ok && raw != nil {
			if s := strings.TrimSpace(fmt.Sprintf("%v", raw)); s != "" && s != "<nil>" {
				return s
			}
		}
	}
	return ""
}

func (server *Server) dispatchViaSignupGateways(phone, code string) (bool, []string) {
	rows, err := server.db.Query(`
		SELECT id, COALESCE(name, ''), endpoint_url, http_method, COALESCE(bearer_token, ''),
		       COALESCE(sender_id, ''), body_template, phone_format, timeout_seconds, priority
		FROM signup_register_gateways
		WHERE is_active = true
		ORDER BY priority ASC, id ASC
	`)
	if err != nil {
		return false, []string{fmt.Sprintf("signup_register_gateways query error: %v", err)}
	}

	type sgRow struct {
		id             int64
		name           string
		endpoint       string
		method         string
		tokenCipher    string
		senderID       string
		bodyTemplate   string
		phoneFormat    string
		timeoutSeconds int
		priority       int
	}
	var gateways []sgRow
	for rows.Next() {
		var g sgRow
		if rows.Scan(&g.id, &g.name, &g.endpoint, &g.method, &g.tokenCipher, &g.senderID, &g.bodyTemplate, &g.phoneFormat, &g.timeoutSeconds, &g.priority) == nil {
			gateways = append(gateways, g)
		}
	}
	rows.Close()

	enc, _ := crypto.NewLaravelEncrypter(os.Getenv("APP_KEY"))
	var errs []string

	for _, gw := range gateways {
		bearerToken, decErr := enc.DecryptStringOrPlaintext(gw.tokenCipher)
		if decErr != nil {
			errMsg := fmt.Sprintf("signup gateway [%s] bearer_token decrypt failed: %v", gw.name, decErr)
			log.Printf("[OTP SMS] %s", errMsg)
			errs = append(errs, errMsg)
			continue
		}

		body := strings.ReplaceAll(gw.bodyTemplate, "{otp}", code)
		body = strings.ReplaceAll(body, "{minutes}", fmt.Sprintf("%d", otpExpiryMinutes))
		numbers := formatSignupGatewayPhone(phone, gw.phoneFormat)

		payload := map[string]string{
			"sender_id": gw.senderID,
			"numbers":   numbers,
			"body":      body,
		}

		timeout := time.Duration(gw.timeoutSeconds) * time.Second
		if timeout <= 0 {
			timeout = 15 * time.Second
		}
		client := &http.Client{Timeout: timeout}

		// Retry transient failures matching Laravel SignupRegisterGatewaySender retry([100ms, 500ms]).
		retryDelays := []time.Duration{0, 150 * time.Millisecond, 500 * time.Millisecond}
		var lastErr string
		for attempt, delay := range retryDelays {
			if delay > 0 {
				time.Sleep(delay)
			}

			var request *http.Request
			var reqErr error
			if strings.EqualFold(gw.method, "GET") {
				parsed, parseErr := url.Parse(gw.endpoint)
				if parseErr != nil {
					lastErr = fmt.Sprintf("invalid endpoint URL: %v", parseErr)
					break
				}
				query := parsed.Query()
				for key, value := range payload {
					query.Set(key, value)
				}
				parsed.RawQuery = query.Encode()
				request, reqErr = http.NewRequest(http.MethodGet, parsed.String(), nil)
			} else {
				encoded, marshalErr := json.Marshal(payload)
				if marshalErr != nil {
					lastErr = fmt.Sprintf("payload marshal error: %v", marshalErr)
					break
				}
				request, reqErr = http.NewRequest(http.MethodPost, gw.endpoint, bytes.NewReader(encoded))
				if request != nil {
					request.Header.Set("Content-Type", "application/json")
				}
			}
			if reqErr != nil || request == nil {
				lastErr = fmt.Sprintf("request build error: %v", reqErr)
				break
			}

			request.Header.Set("Accept", "application/json")
			if bearerToken != "" {
				request.Header.Set("Authorization", "Bearer "+bearerToken)
			}

			response, sendErr := client.Do(request)
			if sendErr != nil {
				lastErr = fmt.Sprintf("network error (attempt %d): %v", attempt+1, sendErr)
				continue
			}

			respBody, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
			_ = response.Body.Close()

			if response.StatusCode >= 200 && response.StatusCode < 300 {
				// Reject explicit application-level failure payloads even on 200 OK.
				var parsedResp map[string]any
				if json.Unmarshal(respBody, &parsedResp) == nil {
					if succ, has := parsedResp["success"].(bool); has && !succ {
						lastErr = fmt.Sprintf("HTTP %d returned success=false: %s", response.StatusCode, strings.TrimSpace(string(respBody)))
						break
					}
				}
				log.Printf("[OTP SMS] Delivered successfully via signup register gateway [%s] (priority %d, HTTP %d) to %s", gw.name, gw.priority, response.StatusCode, phone)
				return true, nil
			}

			lastErr = fmt.Sprintf("HTTP %d: %s", response.StatusCode, strings.TrimSpace(string(respBody)))
			if response.StatusCode < 500 && response.StatusCode != http.StatusTooManyRequests {
				// Don't retry 4xx auth/validation errors.
				break
			}
		}

		if lastErr != "" {
			errMsg := fmt.Sprintf("signup gateway [%s] (priority %d) failed: %s", gw.name, gw.priority, lastErr)
			log.Printf("[OTP SMS] %s — attempting next gateway", errMsg)
			errs = append(errs, errMsg)
		}
	}

	return false, errs
}

func formatSignupGatewayPhone(phone, format string) string {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}

		return -1
	}, phone)

	if strings.EqualFold(format, "e164") {
		if strings.HasPrefix(phone, "+") {
			return phone
		}

		return "+" + digits
	}

	if strings.HasPrefix(digits, "880") && len(digits) == 13 {
		return digits[2:]
	}

	return digits
}

func generateOTP() (string, error) {
	value, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%06d", value.Int64()+100000), nil
}

func randomToken(length int) (string, error) {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

	result := make([]byte, length)
	for i := range result {
		index, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		result[i] = alphabet[index.Int64()]
	}

	return string(result), nil
}
