package httpapi

import (
	"database/sql"
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
)

// ============================================================================
// Countries CRUD — mirrors App\Filament\Admin\Resources\Settings\Countries
// ============================================================================

type countryAdminItem struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	Code           string `json:"code"`
	ISOAlpha2      string `json:"iso_alpha2"`
	ISO2           string `json:"iso2"`
	OperatorsCount int    `json:"operators_count"`
	IsActive       bool   `json:"is_active"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

type countryPayload struct {
	Name      string `json:"name"`
	Code      string `json:"code"`
	ISOAlpha2 string `json:"iso_alpha2"`
	ISO2      string `json:"iso2"`
	IsActive  *bool  `json:"is_active"`
}

func (server *Server) countries(context fiber.Ctx) error {
	page, perPage, _ := parseReportPagination(context, 10)
	search := strings.TrimSpace(context.Query("search"))
	activeFilter := strings.ToLower(strings.TrimSpace(context.Query("is_active")))

	where := "WHERE 1 = 1"
	args := make([]any, 0, 4)
	if search != "" {
		where += " AND (c.name LIKE ? OR c.code LIKE ? OR COALESCE(c.iso_alpha2, '') LIKE ?)"
		term := "%" + search + "%"
		args = append(args, term, term, term)
	}
	if activeFilter == "1" || activeFilter == "true" {
		where += " AND c.is_active = 1"
	} else if activeFilter == "0" || activeFilter == "false" {
		where += " AND c.is_active = 0"
	}

	var total int
	if err := server.db.QueryRow("SELECT COUNT(*) FROM countries c "+where, args...).Scan(&total); err != nil {
		return databaseError(context, err)
	}

	dir := "ASC"
	if strings.EqualFold(context.Query("dir"), "desc") {
		dir = "DESC"
	}
	orderBy := "c.name " + dir + ", c.id ASC"
	switch context.Query("sort") {
	case "name":
		orderBy = "c.name " + dir + ", c.id ASC"
	case "code":
		orderBy = "c.code " + dir + ", c.id ASC"
	case "iso_alpha2", "iso2":
		orderBy = "c.iso_alpha2 " + dir + ", c.id ASC"
	case "operators_count":
		orderBy = "operators_count " + dir + ", c.id ASC"
	case "is_active":
		orderBy = "c.is_active " + dir + ", c.id ASC"
	}

	pageArgs := append(append([]any{}, args...), perPage, (page-1)*perPage)
	rows, err := server.db.Query(`
		SELECT c.id, c.name, c.code, COALESCE(c.iso_alpha2, ''),
		       (SELECT COUNT(*) FROM operators o WHERE o.country_id = c.id) AS operators_count,
		       c.is_active, c.created_at, c.updated_at
		FROM countries c
		`+where+`
		ORDER BY `+orderBy+`
		LIMIT ? OFFSET ?
	`, pageArgs...)
	if err != nil {
		return databaseError(context, err)
	}
	defer rows.Close()

	items := make([]countryAdminItem, 0)
	for rows.Next() {
		var item countryAdminItem
		var createdAt, updatedAt sql.NullTime
		if err := rows.Scan(&item.ID, &item.Name, &item.Code, &item.ISOAlpha2, &item.OperatorsCount, &item.IsActive, &createdAt, &updatedAt); err != nil {
			return databaseError(context, err)
		}
		item.ISO2 = item.ISOAlpha2
		if createdAt.Valid {
			item.CreatedAt = createdAt.Time.Format(time.RFC3339)
		}
		if updatedAt.Valid {
			item.UpdatedAt = updatedAt.Time.Format(time.RFC3339)
		}
		items = append(items, item)
	}

	lastPage := int(math.Ceil(float64(total) / float64(perPage)))
	if lastPage < 1 {
		lastPage = 1
	}
	return context.JSON(fiber.Map{
		"data": items,
		"meta": fiber.Map{"page": page, "per_page": perPage, "total": total, "last_page": lastPage},
	})
}

func (server *Server) countryDetail(context fiber.Ctx) error {
	id, err := strconv.ParseInt(context.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Country not found."})
	}
	var item countryAdminItem
	var createdAt, updatedAt sql.NullTime
	err = server.db.QueryRow(`
		SELECT c.id, c.name, c.code, COALESCE(c.iso_alpha2, ''),
		       (SELECT COUNT(*) FROM operators o WHERE o.country_id = c.id) AS operators_count,
		       c.is_active, c.created_at, c.updated_at
		FROM countries c WHERE c.id = ?
	`, id).Scan(&item.ID, &item.Name, &item.Code, &item.ISOAlpha2, &item.OperatorsCount, &item.IsActive, &createdAt, &updatedAt)
	if err == sql.ErrNoRows {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Country not found."})
	}
	if err != nil {
		return databaseError(context, err)
	}
	item.ISO2 = item.ISOAlpha2
	if createdAt.Valid {
		item.CreatedAt = createdAt.Time.Format(time.RFC3339)
	}
	if updatedAt.Valid {
		item.UpdatedAt = updatedAt.Time.Format(time.RFC3339)
	}

	type relatedOp struct {
		ID       int64    `json:"id"`
		Name     string   `json:"name"`
		Codes    []string `json:"codes"`
		IsActive bool     `json:"is_active"`
	}
	ops := make([]relatedOp, 0)
	if rows, err := server.db.Query(`SELECT id, name, COALESCE(codes, ''), is_active FROM operators WHERE country_id = ? ORDER BY name ASC`, id); err == nil {
		defer rows.Close()
		for rows.Next() {
			var op relatedOp
			var rawCodes string
			if rows.Scan(&op.ID, &op.Name, &rawCodes, &op.IsActive) == nil {
				op.Codes = parseOperatorCodes(rawCodes)
				ops = append(ops, op)
			}
		}
	}

	return context.JSON(fiber.Map{"data": item, "operators": ops})
}

func validateCountryPayload(body []byte) (name, code, iso string, isActive bool, errMsg string) {
	var p countryPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return "", "", "", true, "Invalid request payload."
	}
	name = strings.TrimSpace(p.Name)
	code = strings.TrimSpace(p.Code)
	iso = strings.ToUpper(strings.TrimSpace(p.ISOAlpha2))
	if iso == "" {
		iso = strings.ToUpper(strings.TrimSpace(p.ISO2))
	}
	isActive = true
	if p.IsActive != nil {
		isActive = *p.IsActive
	}
	if name == "" {
		return "", "", "", true, "The name field is required."
	}
	if code == "" {
		return "", "", "", true, "The country code field is required."
	}
	if len(code) > 8 {
		return "", "", "", true, "The country code must not exceed 8 characters."
	}
	if len(iso) > 2 {
		return "", "", "", true, "The ISO Alpha-2 code must not exceed 2 characters."
	}
	return name, code, iso, isActive, ""
}

func (server *Server) createCountry(context fiber.Ctx) error {
	name, code, iso, isActive, errMsg := validateCountryPayload(context.Body())
	if errMsg != "" {
		return context.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{"message": errMsg})
	}
	var existing int64
	if server.db.QueryRow("SELECT id FROM countries WHERE code = ?", code).Scan(&existing) == nil {
		return context.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{"message": "A country with this code already exists."})
	}
	result, err := server.db.Exec(`
		INSERT INTO countries (name, code, iso_alpha2, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, NOW(), NOW())
	`, name, code, iso, isActive)
	if err != nil {
		return databaseError(context, err)
	}
	id, _ := result.LastInsertId()
	return context.Status(http.StatusCreated).JSON(fiber.Map{"message": "Country created.", "id": id})
}

func (server *Server) updateCountry(context fiber.Ctx) error {
	id, err := strconv.ParseInt(context.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Country not found."})
	}
	name, code, iso, isActive, errMsg := validateCountryPayload(context.Body())
	if errMsg != "" {
		return context.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{"message": errMsg})
	}
	var existing int64
	if server.db.QueryRow("SELECT id FROM countries WHERE code = ? AND id <> ?", code, id).Scan(&existing) == nil {
		return context.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{"message": "Another country with this code already exists."})
	}
	result, err := server.db.Exec(`
		UPDATE countries SET name = ?, code = ?, iso_alpha2 = ?, is_active = ?, updated_at = NOW()
		WHERE id = ?
	`, name, code, iso, isActive, id)
	if err != nil {
		return databaseError(context, err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		var check int64
		if server.db.QueryRow("SELECT id FROM countries WHERE id = ?", id).Scan(&check) != nil {
			return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Country not found."})
		}
	}
	return context.JSON(fiber.Map{"message": "Country updated."})
}

func (server *Server) deleteCountry(context fiber.Ctx) error {
	id, err := strconv.ParseInt(context.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Country not found."})
	}
	result, err := server.db.Exec("DELETE FROM countries WHERE id = ?", id)
	if err != nil {
		return databaseError(context, err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Country not found."})
	}
	return context.JSON(fiber.Map{"message": "Country deleted."})
}

func (server *Server) bulkDeleteCountries(context fiber.Ctx) error {
	return server.bulkHardDelete(context, "countries", "country", "countries")
}

// ============================================================================
// Operators CRUD — mirrors App\Filament\Admin\Resources\Settings\Operators
// ============================================================================

type operatorAdminItem struct {
	ID              int64    `json:"id"`
	CountryID       int64    `json:"country_id"`
	CountryName     string   `json:"country_name"`
	Name            string   `json:"name"`
	Codes           []string `json:"codes"`
	CodesText       string   `json:"codes_text"`
	MaskingPrice    *float64 `json:"masking_price"`
	NonMaskingPrice *float64 `json:"non_masking_price"`
	IsActive        bool     `json:"is_active"`
	CreatedAt       string   `json:"created_at"`
	UpdatedAt       string   `json:"updated_at"`
}

func parseOperatorCodes(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return []string{}
	}
	out := make([]string, 0)
	seen := map[string]bool{}
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	if strings.HasPrefix(trimmed, "[") {
		var arr []any
		if json.Unmarshal([]byte(trimmed), &arr) == nil {
			for _, v := range arr {
				add(toString(v))
			}
			return out
		}
	}
	for _, part := range strings.Split(trimmed, ",") {
		add(part)
	}
	return out
}

func (server *Server) operators(context fiber.Ctx) error {
	page, perPage, _ := parseReportPagination(context, 10)
	search := strings.TrimSpace(context.Query("search"))
	countryIDStr := strings.TrimSpace(context.Query("country_id"))
	activeFilter := strings.ToLower(strings.TrimSpace(context.Query("is_active")))

	where := "WHERE 1 = 1"
	args := make([]any, 0, 5)
	if search != "" {
		where += " AND (o.name LIKE ? OR COALESCE(o.codes, '') LIKE ? OR COALESCE(c.name, '') LIKE ?)"
		term := "%" + search + "%"
		args = append(args, term, term, term)
	}
	if countryIDStr != "" {
		if cid, err := strconv.ParseInt(countryIDStr, 10, 64); err == nil && cid > 0 {
			where += " AND o.country_id = ?"
			args = append(args, cid)
		}
	}
	if activeFilter == "1" || activeFilter == "true" {
		where += " AND o.is_active = 1"
	} else if activeFilter == "0" || activeFilter == "false" {
		where += " AND o.is_active = 0"
	}

	var total int
	if err := server.db.QueryRow(`
		SELECT COUNT(*) FROM operators o LEFT JOIN countries c ON c.id = o.country_id `+where, args...,
	).Scan(&total); err != nil {
		return databaseError(context, err)
	}

	dir := "ASC"
	if strings.EqualFold(context.Query("dir"), "desc") {
		dir = "DESC"
	}
	orderBy := "o.name " + dir + ", o.id ASC"
	switch context.Query("sort") {
	case "country_name":
		orderBy = "c.name " + dir + ", o.name ASC"
	case "name":
		orderBy = "o.name " + dir + ", o.id ASC"
	case "masking_price":
		orderBy = "o.masking_price " + dir + ", o.id ASC"
	case "non_masking_price":
		orderBy = "o.non_masking_price " + dir + ", o.id ASC"
	case "is_active":
		orderBy = "o.is_active " + dir + ", o.id ASC"
	}

	pageArgs := append(append([]any{}, args...), perPage, (page-1)*perPage)
	rows, err := server.db.Query(`
		SELECT o.id, o.country_id, COALESCE(c.name, ''), o.name, COALESCE(o.codes, ''),
		       o.masking_price, o.non_masking_price, o.is_active, o.created_at, o.updated_at
		FROM operators o
		LEFT JOIN countries c ON c.id = o.country_id
		`+where+`
		ORDER BY `+orderBy+`
		LIMIT ? OFFSET ?
	`, pageArgs...)
	if err != nil {
		return databaseError(context, err)
	}
	defer rows.Close()

	items := make([]operatorAdminItem, 0)
	for rows.Next() {
		var item operatorAdminItem
		var rawCodes string
		var masking, nonMasking sql.NullFloat64
		var createdAt, updatedAt sql.NullTime
		if err := rows.Scan(
			&item.ID, &item.CountryID, &item.CountryName, &item.Name, &rawCodes,
			&masking, &nonMasking, &item.IsActive, &createdAt, &updatedAt,
		); err != nil {
			return databaseError(context, err)
		}
		item.Codes = parseOperatorCodes(rawCodes)
		item.CodesText = strings.Join(item.Codes, ", ")
		if masking.Valid {
			v := masking.Float64
			item.MaskingPrice = &v
		}
		if nonMasking.Valid {
			v := nonMasking.Float64
			item.NonMaskingPrice = &v
		}
		if createdAt.Valid {
			item.CreatedAt = createdAt.Time.Format(time.RFC3339)
		}
		if updatedAt.Valid {
			item.UpdatedAt = updatedAt.Time.Format(time.RFC3339)
		}
		items = append(items, item)
	}

	lastPage := int(math.Ceil(float64(total) / float64(perPage)))
	if lastPage < 1 {
		lastPage = 1
	}
	return context.JSON(fiber.Map{
		"data": items,
		"meta": fiber.Map{"page": page, "per_page": perPage, "total": total, "last_page": lastPage},
	})
}

func (server *Server) operatorDetail(context fiber.Ctx) error {
	id, err := strconv.ParseInt(context.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Operator not found."})
	}
	var item operatorAdminItem
	var rawCodes string
	var masking, nonMasking sql.NullFloat64
	var createdAt, updatedAt sql.NullTime
	err = server.db.QueryRow(`
		SELECT o.id, o.country_id, COALESCE(c.name, ''), o.name, COALESCE(o.codes, ''),
		       o.masking_price, o.non_masking_price, o.is_active, o.created_at, o.updated_at
		FROM operators o
		LEFT JOIN countries c ON c.id = o.country_id
		WHERE o.id = ?
	`, id).Scan(
		&item.ID, &item.CountryID, &item.CountryName, &item.Name, &rawCodes,
		&masking, &nonMasking, &item.IsActive, &createdAt, &updatedAt,
	)
	if err == sql.ErrNoRows {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Operator not found."})
	}
	if err != nil {
		return databaseError(context, err)
	}
	item.Codes = parseOperatorCodes(rawCodes)
	item.CodesText = strings.Join(item.Codes, ", ")
	if masking.Valid {
		v := masking.Float64
		item.MaskingPrice = &v
	}
	if nonMasking.Valid {
		v := nonMasking.Float64
		item.NonMaskingPrice = &v
	}
	if createdAt.Valid {
		item.CreatedAt = createdAt.Time.Format(time.RFC3339)
	}
	if updatedAt.Valid {
		item.UpdatedAt = updatedAt.Time.Format(time.RFC3339)
	}
	return context.JSON(fiber.Map{"data": item})
}

type operatorPayload struct {
	CountryID       int64    `json:"country_id"`
	Name            string   `json:"name"`
	Codes           []string `json:"codes"`
	MaskingPrice    *float64 `json:"masking_price"`
	NonMaskingPrice *float64 `json:"non_masking_price"`
	IsActive        *bool    `json:"is_active"`
}

func (server *Server) validateOperatorPayload(body []byte) (operatorPayload, string, string) {
	var p operatorPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return p, "", "Invalid request payload."
	}
	p.Name = strings.TrimSpace(p.Name)
	if p.CountryID < 1 {
		return p, "", "The country field is required."
	}
	var cid int64
	if server.db.QueryRow("SELECT id FROM countries WHERE id = ?", p.CountryID).Scan(&cid) != nil {
		return p, "", "The selected country is invalid."
	}
	if p.Name == "" {
		return p, "", "The operator name field is required."
	}
	cleaned := make([]string, 0, len(p.Codes))
	seen := map[string]bool{}
	for _, c := range p.Codes {
		c = strings.TrimSpace(c)
		if c != "" && !seen[c] {
			seen[c] = true
			cleaned = append(cleaned, c)
		}
	}
	if len(cleaned) == 0 {
		return p, "", "At least one operator prefix code is required."
	}
	if p.MaskingPrice != nil && *p.MaskingPrice < 0 {
		return p, "", "Masking price must be 0 or greater."
	}
	if p.NonMaskingPrice != nil && *p.NonMaskingPrice < 0 {
		return p, "", "Non-masking price must be 0 or greater."
	}
	codesJSON, _ := json.Marshal(cleaned)
	return p, string(codesJSON), ""
}

func (server *Server) createOperator(context fiber.Ctx) error {
	p, codesJSON, errMsg := server.validateOperatorPayload(context.Body())
	if errMsg != "" {
		return context.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{"message": errMsg})
	}
	isActive := true
	if p.IsActive != nil {
		isActive = *p.IsActive
	}
	maskVal := 0.0
	if p.MaskingPrice != nil {
		maskVal = *p.MaskingPrice
	}
	nonMaskVal := 0.0
	if p.NonMaskingPrice != nil {
		nonMaskVal = *p.NonMaskingPrice
	}
	result, err := server.db.Exec(`
		INSERT INTO operators (country_id, name, codes, masking_price, non_masking_price, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, NOW(), NOW())
	`, p.CountryID, p.Name, codesJSON, maskVal, nonMaskVal, isActive)
	if err != nil {
		return databaseError(context, err)
	}
	id, _ := result.LastInsertId()
	return context.Status(http.StatusCreated).JSON(fiber.Map{"message": "Operator created.", "id": id})
}

func (server *Server) updateOperator(context fiber.Ctx) error {
	id, err := strconv.ParseInt(context.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Operator not found."})
	}
	p, codesJSON, errMsg := server.validateOperatorPayload(context.Body())
	if errMsg != "" {
		return context.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{"message": errMsg})
	}
	isActive := true
	if p.IsActive != nil {
		isActive = *p.IsActive
	}
	maskVal := 0.0
	if p.MaskingPrice != nil {
		maskVal = *p.MaskingPrice
	}
	nonMaskVal := 0.0
	if p.NonMaskingPrice != nil {
		nonMaskVal = *p.NonMaskingPrice
	}
	result, err := server.db.Exec(`
		UPDATE operators
		SET country_id = ?, name = ?, codes = ?, masking_price = ?, non_masking_price = ?, is_active = ?, updated_at = NOW()
		WHERE id = ?
	`, p.CountryID, p.Name, codesJSON, maskVal, nonMaskVal, isActive, id)
	if err != nil {
		return databaseError(context, err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		var check int64
		if server.db.QueryRow("SELECT id FROM operators WHERE id = ?", id).Scan(&check) != nil {
			return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Operator not found."})
		}
	}
	return context.JSON(fiber.Map{"message": "Operator updated."})
}

func (server *Server) deleteOperator(context fiber.Ctx) error {
	id, err := strconv.ParseInt(context.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Operator not found."})
	}
	result, err := server.db.Exec("DELETE FROM operators WHERE id = ?", id)
	if err != nil {
		return databaseError(context, err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Operator not found."})
	}
	return context.JSON(fiber.Map{"message": "Operator deleted."})
}

func (server *Server) bulkDeleteOperators(context fiber.Ctx) error {
	return server.bulkHardDelete(context, "operators", "operator", "operators")
}

// ============================================================================
// Email (SMTP) Gateways CRUD — mirrors EmailGatewayResource
// ============================================================================

type emailGatewayAdminItem struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Username    string `json:"username"`
	HasPassword bool   `json:"has_password"`
	Encryption  string `json:"encryption"`
	FromAddress string `json:"from_address"`
	FromName    string `json:"from_name"`
	Priority    int    `json:"priority"`
	IsActive    bool   `json:"is_active"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func (server *Server) ensureEmailGatewaysTable() {
	_, _ = server.db.Exec(`
		CREATE TABLE IF NOT EXISTS email_gateways (
			id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			host VARCHAR(255) NOT NULL,
			port INT UNSIGNED NOT NULL DEFAULT 587,
			username VARCHAR(255) NULL,
			password TEXT NULL,
			encryption VARCHAR(32) NULL DEFAULT 'tls',
			from_address VARCHAR(255) NULL,
			from_name VARCHAR(255) NULL,
			priority INT UNSIGNED NOT NULL DEFAULT 1,
			is_active TINYINT(1) NOT NULL DEFAULT 1,
			created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
	`)
}

func (server *Server) encryptSecretIfPossible(plain string) string {
	plain = strings.TrimSpace(plain)
	if plain == "" {
		return ""
	}
	if enc, err := server.getEncrypter(); err == nil && enc != nil {
		if encrypted, err := enc.Encrypt([]byte(plain)); err == nil {
			return encrypted
		}
	}
	return plain
}

func (server *Server) emailGateways(context fiber.Ctx) error {
	server.ensureEmailGatewaysTable()
	page, perPage, _ := parseReportPagination(context, 10)
	search := strings.TrimSpace(context.Query("search"))
	activeFilter := strings.ToLower(strings.TrimSpace(context.Query("is_active")))

	where := "WHERE 1 = 1"
	args := make([]any, 0, 5)
	if search != "" {
		where += " AND (name LIKE ? OR host LIKE ? OR COALESCE(from_address, '') LIKE ? OR COALESCE(username, '') LIKE ?)"
		term := "%" + search + "%"
		args = append(args, term, term, term, term)
	}
	if activeFilter == "1" || activeFilter == "true" {
		where += " AND is_active = 1"
	} else if activeFilter == "0" || activeFilter == "false" {
		where += " AND is_active = 0"
	}

	var total int
	if err := server.db.QueryRow("SELECT COUNT(*) FROM email_gateways "+where, args...).Scan(&total); err != nil {
		return databaseError(context, err)
	}

	dir := "ASC"
	if strings.EqualFold(context.Query("dir"), "desc") {
		dir = "DESC"
	}
	orderBy := "priority " + dir + ", id ASC"
	switch context.Query("sort") {
	case "priority":
		orderBy = "priority " + dir + ", id ASC"
	case "name":
		orderBy = "name " + dir + ", id ASC"
	case "host":
		orderBy = "host " + dir + ", id ASC"
	case "is_active":
		orderBy = "is_active " + dir + ", priority ASC"
	case "updated_at":
		orderBy = "updated_at " + dir + ", id ASC"
	}

	pageArgs := append(append([]any{}, args...), perPage, (page-1)*perPage)
	rows, err := server.db.Query(`
		SELECT id, name, host, port, COALESCE(username, ''), COALESCE(password, ''),
		       COALESCE(encryption, 'none'), COALESCE(from_address, ''), COALESCE(from_name, ''),
		       priority, is_active, created_at, updated_at
		FROM email_gateways
		`+where+`
		ORDER BY `+orderBy+`
		LIMIT ? OFFSET ?
	`, pageArgs...)
	if err != nil {
		return databaseError(context, err)
	}
	defer rows.Close()

	items := make([]emailGatewayAdminItem, 0)
	for rows.Next() {
		var item emailGatewayAdminItem
		var rawPassword string
		var createdAt, updatedAt sql.NullTime
		if err := rows.Scan(
			&item.ID, &item.Name, &item.Host, &item.Port, &item.Username, &rawPassword,
			&item.Encryption, &item.FromAddress, &item.FromName,
			&item.Priority, &item.IsActive, &createdAt, &updatedAt,
		); err != nil {
			return databaseError(context, err)
		}
		item.HasPassword = strings.TrimSpace(rawPassword) != ""
		if createdAt.Valid {
			item.CreatedAt = createdAt.Time.Format(time.RFC3339)
		}
		if updatedAt.Valid {
			item.UpdatedAt = updatedAt.Time.Format(time.RFC3339)
		}
		items = append(items, item)
	}

	lastPage := int(math.Ceil(float64(total) / float64(perPage)))
	if lastPage < 1 {
		lastPage = 1
	}
	return context.JSON(fiber.Map{
		"data": items,
		"meta": fiber.Map{"page": page, "per_page": perPage, "total": total, "last_page": lastPage},
	})
}

func (server *Server) emailGatewayDetail(context fiber.Ctx) error {
	server.ensureEmailGatewaysTable()
	id, err := strconv.ParseInt(context.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Email gateway not found."})
	}
	var item emailGatewayAdminItem
	var rawPassword string
	var createdAt, updatedAt sql.NullTime
	err = server.db.QueryRow(`
		SELECT id, name, host, port, COALESCE(username, ''), COALESCE(password, ''),
		       COALESCE(encryption, 'none'), COALESCE(from_address, ''), COALESCE(from_name, ''),
		       priority, is_active, created_at, updated_at
		FROM email_gateways WHERE id = ?
	`, id).Scan(
		&item.ID, &item.Name, &item.Host, &item.Port, &item.Username, &rawPassword,
		&item.Encryption, &item.FromAddress, &item.FromName,
		&item.Priority, &item.IsActive, &createdAt, &updatedAt,
	)
	if err == sql.ErrNoRows {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Email gateway not found."})
	}
	if err != nil {
		return databaseError(context, err)
	}
	item.HasPassword = strings.TrimSpace(rawPassword) != ""
	if createdAt.Valid {
		item.CreatedAt = createdAt.Time.Format(time.RFC3339)
	}
	if updatedAt.Valid {
		item.UpdatedAt = updatedAt.Time.Format(time.RFC3339)
	}
	return context.JSON(fiber.Map{"data": item})
}

type emailGatewayPayload struct {
	Name        string `json:"name"`
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	Encryption  string `json:"encryption"`
	FromAddress string `json:"from_address"`
	FromName    string `json:"from_name"`
	Priority    int    `json:"priority"`
	IsActive    *bool  `json:"is_active"`
}

func validateEmailGatewayPayload(body []byte) (emailGatewayPayload, string) {
	var p emailGatewayPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return p, "Invalid request payload."
	}
	p.Name = strings.TrimSpace(p.Name)
	p.Host = strings.TrimSpace(p.Host)
	p.Username = strings.TrimSpace(p.Username)
	p.FromAddress = strings.TrimSpace(p.FromAddress)
	p.FromName = strings.TrimSpace(p.FromName)
	p.Encryption = strings.ToLower(strings.TrimSpace(p.Encryption))
	if p.Encryption == "" {
		p.Encryption = "tls"
	}
	if p.Encryption != "tls" && p.Encryption != "ssl" && p.Encryption != "none" {
		return p, "Encryption must be tls, ssl, or none."
	}
	if p.Name == "" {
		return p, "The gateway name field is required."
	}
	if p.Host == "" {
		return p, "The SMTP host field is required."
	}
	if p.Port < 1 || p.Port > 65535 {
		p.Port = 587
	}
	if p.Priority < 1 {
		p.Priority = 1
	}
	return p, ""
}

func (server *Server) createEmailGateway(context fiber.Ctx) error {
	server.ensureEmailGatewaysTable()
	p, errMsg := validateEmailGatewayPayload(context.Body())
	if errMsg != "" {
		return context.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{"message": errMsg})
	}
	isActive := true
	if p.IsActive != nil {
		isActive = *p.IsActive
	}
	var passwordVal any
	if strings.TrimSpace(p.Password) != "" {
		passwordVal = server.encryptSecretIfPossible(p.Password)
	}
	result, err := server.db.Exec(`
		INSERT INTO email_gateways
			(name, host, port, username, password, encryption, from_address, from_name, priority, is_active, created_at, updated_at)
		VALUES (?, ?, ?, NULLIF(?, ''), ?, ?, NULLIF(?, ''), NULLIF(?, ''), ?, ?, NOW(), NOW())
	`, p.Name, p.Host, p.Port, p.Username, passwordVal, p.Encryption, p.FromAddress, p.FromName, p.Priority, isActive)
	if err != nil {
		return databaseError(context, err)
	}
	id, _ := result.LastInsertId()
	return context.Status(http.StatusCreated).JSON(fiber.Map{"message": "Email gateway created.", "id": id})
}

func (server *Server) updateEmailGateway(context fiber.Ctx) error {
	server.ensureEmailGatewaysTable()
	id, err := strconv.ParseInt(context.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Email gateway not found."})
	}
	p, errMsg := validateEmailGatewayPayload(context.Body())
	if errMsg != "" {
		return context.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{"message": errMsg})
	}
	isActive := true
	if p.IsActive != nil {
		isActive = *p.IsActive
	}

	var result sql.Result
	if strings.TrimSpace(p.Password) != "" {
		encPass := server.encryptSecretIfPossible(p.Password)
		result, err = server.db.Exec(`
			UPDATE email_gateways
			SET name = ?, host = ?, port = ?, username = NULLIF(?, ''), password = ?, encryption = ?,
			    from_address = NULLIF(?, ''), from_name = NULLIF(?, ''), priority = ?, is_active = ?, updated_at = NOW()
			WHERE id = ?
		`, p.Name, p.Host, p.Port, p.Username, encPass, p.Encryption, p.FromAddress, p.FromName, p.Priority, isActive, id)
	} else {
		result, err = server.db.Exec(`
			UPDATE email_gateways
			SET name = ?, host = ?, port = ?, username = NULLIF(?, ''), encryption = ?,
			    from_address = NULLIF(?, ''), from_name = NULLIF(?, ''), priority = ?, is_active = ?, updated_at = NOW()
			WHERE id = ?
		`, p.Name, p.Host, p.Port, p.Username, p.Encryption, p.FromAddress, p.FromName, p.Priority, isActive, id)
	}
	if err != nil {
		return databaseError(context, err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		var check int64
		if server.db.QueryRow("SELECT id FROM email_gateways WHERE id = ?", id).Scan(&check) != nil {
			return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Email gateway not found."})
		}
	}
	return context.JSON(fiber.Map{"message": "Email gateway updated."})
}

func (server *Server) deleteEmailGateway(context fiber.Ctx) error {
	server.ensureEmailGatewaysTable()
	id, err := strconv.ParseInt(context.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Email gateway not found."})
	}
	result, err := server.db.Exec("DELETE FROM email_gateways WHERE id = ?", id)
	if err != nil {
		return databaseError(context, err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Email gateway not found."})
	}
	return context.JSON(fiber.Map{"message": "Email gateway deleted."})
}

func (server *Server) bulkDeleteEmailGateways(context fiber.Ctx) error {
	server.ensureEmailGatewaysTable()
	return server.bulkHardDelete(context, "email_gateways", "email gateway", "email gateways")
}

// ============================================================================
// Signup Register Gateways CRUD — mirrors SignupRegisterGatewayResource
// ============================================================================

type signupGatewayAdminItem struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	EndpointURL    string `json:"endpoint_url"`
	HTTPMethod     string `json:"http_method"`
	HasBearerToken bool   `json:"has_bearer_token"`
	SenderID       string `json:"sender_id"`
	BodyTemplate   string `json:"body_template"`
	PhoneFormat    string `json:"phone_format"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	Priority       int    `json:"priority"`
	IsActive       bool   `json:"is_active"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

func (server *Server) ensureSignupGatewaysTable() {
	_, _ = server.db.Exec(`
		CREATE TABLE IF NOT EXISTS signup_register_gateways (
			id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			endpoint_url VARCHAR(2048) NOT NULL,
			http_method VARCHAR(16) NOT NULL DEFAULT 'POST',
			bearer_token TEXT NULL,
			sender_id VARCHAR(255) NOT NULL,
			body_template VARCHAR(1000) NOT NULL DEFAULT 'Your SMS WhiteInfo verification code is: {otp}. Valid for {minutes} minutes.',
			phone_format VARCHAR(32) NOT NULL DEFAULT 'local_bd',
			timeout_seconds INT UNSIGNED NOT NULL DEFAULT 15,
			priority INT UNSIGNED NOT NULL DEFAULT 1,
			is_active TINYINT(1) NOT NULL DEFAULT 1,
			created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
	`)
}

func (server *Server) signupGateways(context fiber.Ctx) error {
	server.ensureSignupGatewaysTable()
	page, perPage, _ := parseReportPagination(context, 10)
	search := strings.TrimSpace(context.Query("search"))
	activeFilter := strings.ToLower(strings.TrimSpace(context.Query("is_active")))

	where := "WHERE 1 = 1"
	args := make([]any, 0, 5)
	if search != "" {
		where += " AND (name LIKE ? OR endpoint_url LIKE ? OR sender_id LIKE ?)"
		term := "%" + search + "%"
		args = append(args, term, term, term)
	}
	if activeFilter == "1" || activeFilter == "true" {
		where += " AND is_active = 1"
	} else if activeFilter == "0" || activeFilter == "false" {
		where += " AND is_active = 0"
	}

	var total int
	if err := server.db.QueryRow("SELECT COUNT(*) FROM signup_register_gateways "+where, args...).Scan(&total); err != nil {
		return databaseError(context, err)
	}

	dir := "ASC"
	if strings.EqualFold(context.Query("dir"), "desc") {
		dir = "DESC"
	}
	orderBy := "priority " + dir + ", id ASC"
	switch context.Query("sort") {
	case "priority":
		orderBy = "priority " + dir + ", id ASC"
	case "name":
		orderBy = "name " + dir + ", id ASC"
	case "endpoint_url":
		orderBy = "endpoint_url " + dir + ", id ASC"
	case "is_active":
		orderBy = "is_active " + dir + ", priority ASC"
	case "updated_at":
		orderBy = "updated_at " + dir + ", id ASC"
	}

	pageArgs := append(append([]any{}, args...), perPage, (page-1)*perPage)
	rows, err := server.db.Query(`
		SELECT id, name, endpoint_url, COALESCE(http_method, 'POST'), COALESCE(bearer_token, ''),
		       COALESCE(sender_id, ''), COALESCE(body_template, ''), COALESCE(phone_format, 'local_bd'),
		       COALESCE(timeout_seconds, 15), priority, is_active, created_at, updated_at
		FROM signup_register_gateways
		`+where+`
		ORDER BY `+orderBy+`
		LIMIT ? OFFSET ?
	`, pageArgs...)
	if err != nil {
		return databaseError(context, err)
	}
	defer rows.Close()

	items := make([]signupGatewayAdminItem, 0)
	for rows.Next() {
		var item signupGatewayAdminItem
		var rawToken string
		var createdAt, updatedAt sql.NullTime
		if err := rows.Scan(
			&item.ID, &item.Name, &item.EndpointURL, &item.HTTPMethod, &rawToken,
			&item.SenderID, &item.BodyTemplate, &item.PhoneFormat,
			&item.TimeoutSeconds, &item.Priority, &item.IsActive, &createdAt, &updatedAt,
		); err != nil {
			return databaseError(context, err)
		}
		item.HasBearerToken = strings.TrimSpace(rawToken) != ""
		if createdAt.Valid {
			item.CreatedAt = createdAt.Time.Format(time.RFC3339)
		}
		if updatedAt.Valid {
			item.UpdatedAt = updatedAt.Time.Format(time.RFC3339)
		}
		items = append(items, item)
	}

	lastPage := int(math.Ceil(float64(total) / float64(perPage)))
	if lastPage < 1 {
		lastPage = 1
	}
	return context.JSON(fiber.Map{
		"data": items,
		"meta": fiber.Map{"page": page, "per_page": perPage, "total": total, "last_page": lastPage},
	})
}

func (server *Server) signupGatewayDetail(context fiber.Ctx) error {
	server.ensureSignupGatewaysTable()
	id, err := strconv.ParseInt(context.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Signup register gateway not found."})
	}
	var item signupGatewayAdminItem
	var rawToken string
	var createdAt, updatedAt sql.NullTime
	err = server.db.QueryRow(`
		SELECT id, name, endpoint_url, COALESCE(http_method, 'POST'), COALESCE(bearer_token, ''),
		       COALESCE(sender_id, ''), COALESCE(body_template, ''), COALESCE(phone_format, 'local_bd'),
		       COALESCE(timeout_seconds, 15), priority, is_active, created_at, updated_at
		FROM signup_register_gateways WHERE id = ?
	`, id).Scan(
		&item.ID, &item.Name, &item.EndpointURL, &item.HTTPMethod, &rawToken,
		&item.SenderID, &item.BodyTemplate, &item.PhoneFormat,
		&item.TimeoutSeconds, &item.Priority, &item.IsActive, &createdAt, &updatedAt,
	)
	if err == sql.ErrNoRows {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Signup register gateway not found."})
	}
	if err != nil {
		return databaseError(context, err)
	}
	item.HasBearerToken = strings.TrimSpace(rawToken) != ""
	if createdAt.Valid {
		item.CreatedAt = createdAt.Time.Format(time.RFC3339)
	}
	if updatedAt.Valid {
		item.UpdatedAt = updatedAt.Time.Format(time.RFC3339)
	}
	return context.JSON(fiber.Map{"data": item})
}

type signupGatewayPayload struct {
	Name           string `json:"name"`
	EndpointURL    string `json:"endpoint_url"`
	HTTPMethod     string `json:"http_method"`
	BearerToken    string `json:"bearer_token"`
	SenderID       string `json:"sender_id"`
	BodyTemplate   string `json:"body_template"`
	PhoneFormat    string `json:"phone_format"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	Priority       int    `json:"priority"`
	IsActive       *bool  `json:"is_active"`
}

func validateSignupGatewayPayload(body []byte, requireToken bool) (signupGatewayPayload, string) {
	var p signupGatewayPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return p, "Invalid request payload."
	}
	p.Name = strings.TrimSpace(p.Name)
	p.EndpointURL = strings.TrimSpace(p.EndpointURL)
	p.HTTPMethod = strings.ToUpper(strings.TrimSpace(p.HTTPMethod))
	p.BearerToken = strings.TrimSpace(p.BearerToken)
	p.SenderID = strings.TrimSpace(p.SenderID)
	p.BodyTemplate = strings.TrimSpace(p.BodyTemplate)
	p.PhoneFormat = strings.TrimSpace(p.PhoneFormat)

	if p.Name == "" {
		return p, "The gateway name field is required."
	}
	if p.EndpointURL == "" {
		return p, "The endpoint URL field is required."
	}
	if p.HTTPMethod == "" {
		p.HTTPMethod = "POST"
	}
	if p.HTTPMethod != "POST" && p.HTTPMethod != "GET" {
		return p, "HTTP method must be POST or GET."
	}
	if requireToken && p.BearerToken == "" {
		return p, "The bearer access token field is required."
	}
	if p.SenderID == "" {
		return p, "The sender ID field is required."
	}
	if p.BodyTemplate == "" {
		p.BodyTemplate = "Your SMS WhiteInfo verification code is: {otp}. Valid for {minutes} minutes."
	}
	if p.PhoneFormat == "" {
		p.PhoneFormat = "local_bd"
	}
	if p.PhoneFormat != "local_bd" && p.PhoneFormat != "e164" {
		return p, "Phone format must be local_bd or e164."
	}
	if p.TimeoutSeconds < 1 || p.TimeoutSeconds > 60 {
		p.TimeoutSeconds = 15
	}
	if p.Priority < 1 {
		p.Priority = 1
	}
	return p, ""
}

func (server *Server) createSignupGateway(context fiber.Ctx) error {
	server.ensureSignupGatewaysTable()
	p, errMsg := validateSignupGatewayPayload(context.Body(), true)
	if errMsg != "" {
		return context.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{"message": errMsg})
	}
	isActive := true
	if p.IsActive != nil {
		isActive = *p.IsActive
	}
	encToken := server.encryptSecretIfPossible(p.BearerToken)
	result, err := server.db.Exec(`
		INSERT INTO signup_register_gateways
			(name, endpoint_url, http_method, bearer_token, sender_id, body_template, phone_format, timeout_seconds, priority, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())
	`, p.Name, p.EndpointURL, p.HTTPMethod, encToken, p.SenderID, p.BodyTemplate, p.PhoneFormat, p.TimeoutSeconds, p.Priority, isActive)
	if err != nil {
		return databaseError(context, err)
	}
	id, _ := result.LastInsertId()
	return context.Status(http.StatusCreated).JSON(fiber.Map{"message": "Signup register gateway created.", "id": id})
}

func (server *Server) updateSignupGateway(context fiber.Ctx) error {
	server.ensureSignupGatewaysTable()
	id, err := strconv.ParseInt(context.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Signup register gateway not found."})
	}
	p, errMsg := validateSignupGatewayPayload(context.Body(), false)
	if errMsg != "" {
		return context.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{"message": errMsg})
	}
	isActive := true
	if p.IsActive != nil {
		isActive = *p.IsActive
	}
	var result sql.Result
	if p.BearerToken != "" {
		encToken := server.encryptSecretIfPossible(p.BearerToken)
		result, err = server.db.Exec(`
			UPDATE signup_register_gateways
			SET name = ?, endpoint_url = ?, http_method = ?, bearer_token = ?, sender_id = ?,
			    body_template = ?, phone_format = ?, timeout_seconds = ?, priority = ?, is_active = ?, updated_at = NOW()
			WHERE id = ?
		`, p.Name, p.EndpointURL, p.HTTPMethod, encToken, p.SenderID, p.BodyTemplate, p.PhoneFormat, p.TimeoutSeconds, p.Priority, isActive, id)
	} else {
		result, err = server.db.Exec(`
			UPDATE signup_register_gateways
			SET name = ?, endpoint_url = ?, http_method = ?, sender_id = ?,
			    body_template = ?, phone_format = ?, timeout_seconds = ?, priority = ?, is_active = ?, updated_at = NOW()
			WHERE id = ?
		`, p.Name, p.EndpointURL, p.HTTPMethod, p.SenderID, p.BodyTemplate, p.PhoneFormat, p.TimeoutSeconds, p.Priority, isActive, id)
	}
	if err != nil {
		return databaseError(context, err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		var check int64
		if server.db.QueryRow("SELECT id FROM signup_register_gateways WHERE id = ?", id).Scan(&check) != nil {
			return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Signup register gateway not found."})
		}
	}
	return context.JSON(fiber.Map{"message": "Signup register gateway updated."})
}

func (server *Server) deleteSignupGateway(context fiber.Ctx) error {
	server.ensureSignupGatewaysTable()
	id, err := strconv.ParseInt(context.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Signup register gateway not found."})
	}
	result, err := server.db.Exec("DELETE FROM signup_register_gateways WHERE id = ?", id)
	if err != nil {
		return databaseError(context, err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Signup register gateway not found."})
	}
	return context.JSON(fiber.Map{"message": "Signup register gateway deleted."})
}

func (server *Server) bulkDeleteSignupGateways(context fiber.Ctx) error {
	server.ensureSignupGatewaysTable()
	return server.bulkHardDelete(context, "signup_register_gateways", "signup register gateway", "signup register gateways")
}

// bulkHardDelete safely deletes selected integer IDs from an allow-listed settings table.
func (server *Server) bulkHardDelete(context fiber.Ctx, table, singular, plural string) error {
	var payload struct {
		IDs []int64 `json:"ids"`
	}
	if err := json.Unmarshal(context.Body(), &payload); err != nil || len(payload.IDs) == 0 {
		return context.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{"message": "Select at least one " + singular + "."})
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(payload.IDs)), ",")
	args := make([]any, 0, len(payload.IDs))
	for _, id := range payload.IDs {
		args = append(args, id)
	}
	result, err := server.db.Exec("DELETE FROM "+table+" WHERE id IN ("+placeholders+")", args...)
	if err != nil {
		return databaseError(context, err)
	}
	affected, _ := result.RowsAffected()
	return context.JSON(fiber.Map{
		"message":  "Selected " + plural + " deleted.",
		"affected": affected,
	})
}
