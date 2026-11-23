package httpapi

import (
	"database/sql"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
)

// ============================================================================
// Customer Reports — mirrors App\Filament\Admin\Pages\Reports\CustomerReportsPage
// ============================================================================

type customerReportRow struct {
	ID              int64   `json:"id"`
	ReportDate      string  `json:"report_date"`
	UserID          int64   `json:"user_id"`
	BusinessName    string  `json:"business_name"`
	CustomerName    string  `json:"customer_name"`
	Email           string  `json:"email"`
	Phone           string  `json:"phone"`
	Balance         float64 `json:"balance"`
	TotalSMS        int64   `json:"total_sms"`
	DeliveredCount  int64   `json:"delivered_count"`
	FailedCount     int64   `json:"failed_count"`
	MaskingCount    int64   `json:"masking_count"`
	NonMaskingCount int64   `json:"non_masking_count"`
	CustomerSpend   float64 `json:"customer_spend"`
	ProviderCost    float64 `json:"provider_cost"`
	Profit          float64 `json:"profit"`
	LastSMSSent     *string `json:"last_sms_sent"`
}

type customerReportSummary struct {
	TotalCompanies  int64   `json:"total_companies"`
	TotalSMS        int64   `json:"total_sms"`
	DeliveredCount  int64   `json:"delivered_count"`
	FailedCount     int64   `json:"failed_count"`
	MaskingCount    int64   `json:"masking_count"`
	NonMaskingCount int64   `json:"non_masking_count"`
	DeliveryRate    float64 `json:"delivery_rate"`
	FailureRate     float64 `json:"failure_rate"`
	CustomerSpend   float64 `json:"customer_spend"`
	ProviderCost    float64 `json:"provider_cost"`
	TotalProfit     float64 `json:"total_profit"`
	MarginRate      float64 `json:"margin_rate"`
	TotalBalance    float64 `json:"total_balance"`
}

func parseReportDateBounds(fromRaw, toRaw string) (fromDate, toDate string, fromTS, toExclusiveTS string) {
	if parsed, err := time.Parse("2006-01-02", strings.TrimSpace(fromRaw)); err == nil {
		fromDate = parsed.Format("2006-01-02")
		fromTS = parsed.Format("2006-01-02 00:00:00")
	}
	if parsed, err := time.Parse("2006-01-02", strings.TrimSpace(toRaw)); err == nil {
		toDate = parsed.Format("2006-01-02")
		toExclusiveTS = parsed.AddDate(0, 0, 1).Format("2006-01-02 00:00:00")
	}
	return
}

func parseReportPagination(context fiber.Ctx, defaultPerPage int) (page int, perPage int, fetchAll bool) {
	page = 1
	if raw := strings.TrimSpace(context.Query("page")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			page = parsed
		}
	}
	if context.Query("export") == "1" {
		return 1, 20000, true
	}
	rawPerPage := strings.ToLower(strings.TrimSpace(context.Query("per_page")))
	if rawPerPage == "all" {
		return 1, 20000, true
	}
	perPage = defaultPerPage
	if rawPerPage != "" {
		if parsed, err := strconv.Atoi(rawPerPage); err == nil && parsed > 0 {
			if parsed > 500 {
				parsed = 500
			}
			perPage = parsed
		}
	}
	return page, perPage, false
}

func (server *Server) reportsCustomerOptions(context fiber.Ctx) error {
	companies := make([]string, 0)
	if rows, err := server.db.Query(`
		SELECT DISTINCT TRIM(business_name) AS bn
		FROM users
		WHERE type = 'customer' AND deleted_at IS NULL
		  AND business_name IS NOT NULL AND TRIM(business_name) <> ''
		ORDER BY bn ASC
	`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var bn string
			if rows.Scan(&bn) == nil && bn != "" {
				companies = append(companies, bn)
			}
		}
	}

	type customerOpt struct {
		ID           int64  `json:"id"`
		Name         string `json:"name"`
		Email        string `json:"email"`
		BusinessName string `json:"business_name"`
	}
	customers := make([]customerOpt, 0)
	if rows, err := server.db.Query(`
		SELECT id, name, COALESCE(email, ''), COALESCE(business_name, '')
		FROM users
		WHERE type = 'customer' AND deleted_at IS NULL
		ORDER BY name ASC
	`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var opt customerOpt
			if rows.Scan(&opt.ID, &opt.Name, &opt.Email, &opt.BusinessName) == nil {
				customers = append(customers, opt)
			}
		}
	}

	type idNameOpt struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	providers := make([]idNameOpt, 0)
	if rows, err := server.db.Query(`SELECT id, name FROM gateways ORDER BY name ASC`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var opt idNameOpt
			if rows.Scan(&opt.ID, &opt.Name) == nil {
				providers = append(providers, opt)
			}
		}
	}

	senders := make([]idNameOpt, 0)
	if rows, err := server.db.Query(`SELECT id, sender_id FROM senders WHERE deleted_at IS NULL ORDER BY sender_id ASC`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var opt idNameOpt
			if rows.Scan(&opt.ID, &opt.Name) == nil {
				senders = append(senders, opt)
			}
		}
	}

	return context.JSON(fiber.Map{
		"data": fiber.Map{
			"companies": companies,
			"customers": customers,
			"providers": providers,
			"senders":   senders,
		},
	})
}

func (server *Server) reportsCustomer(context fiber.Ctx) error {
	page, perPage, fetchAll := parseReportPagination(context, 25)
	fromDate, toDate, fromTS, toExclusiveTS := parseReportDateBounds(context.Query("from"), context.Query("to"))

	companyName := strings.TrimSpace(context.Query("company_name"))
	customerIDStr := strings.TrimSpace(context.Query("customer_id"))
	smsType := strings.ToLower(strings.TrimSpace(context.Query("sms_type")))
	smsStatus := strings.ToLower(strings.TrimSpace(context.Query("sms_status")))
	gatewayIDStr := strings.TrimSpace(context.Query("gateway_id"))
	senderIDStr := strings.TrimSpace(context.Query("sender_id"))
	groupBy := strings.ToLower(strings.TrimSpace(context.Query("group_by")))
	if groupBy != "customer" {
		groupBy = "daily"
	}
	search := strings.TrimSpace(context.Query("search"))

	where := "WHERE 1 = 1"
	args := make([]any, 0, 12)

	if fromTS != "" {
		where += " AND m.created_at >= ?"
		args = append(args, fromTS)
	}
	if toExclusiveTS != "" {
		where += " AND m.created_at < ?"
		args = append(args, toExclusiveTS)
	}
	if companyName != "" {
		where += " AND u.business_name = ?"
		args = append(args, companyName)
	}
	if customerIDStr != "" {
		if cid, err := strconv.ParseInt(customerIDStr, 10, 64); err == nil && cid > 0 {
			where += " AND m.user_id = ?"
			args = append(args, cid)
		}
	}
	if gatewayIDStr != "" {
		if gid, err := strconv.ParseInt(gatewayIDStr, 10, 64); err == nil && gid > 0 {
			where += " AND m.gateway_id = ?"
			args = append(args, gid)
		}
	}
	if senderIDStr != "" {
		if sid, err := strconv.ParseInt(senderIDStr, 10, 64); err == nil && sid > 0 {
			where += " AND m.sender_id = ?"
			args = append(args, sid)
		}
	}
	switch smsType {
	case "masking":
		where += " AND s.type IN ('alphanumeric', 'shortcode')"
	case "non_masking":
		where += " AND (s.type = 'numeric' OR s.type IS NULL)"
	}
	switch smsStatus {
	case "delivered":
		where += " AND m.status = 'delivered'"
	case "failed":
		where += " AND m.status IN ('failed', 'dlr_failed')"
	case "pending":
		where += " AND m.status IN ('pending', 'processing', 'queued')"
	}
	if search != "" {
		where += " AND (COALESCE(u.business_name, '') LIKE ? OR u.name LIKE ? OR COALESCE(u.email, '') LIKE ?)"
		term := "%" + search + "%"
		args = append(args, term, term, term)
	}

	customerDateLabel := "All Time"
	switch {
	case fromDate != "" && toDate != "":
		customerDateLabel = fromDate + " ~ " + toDate
	case fromDate != "":
		customerDateLabel = "Since " + fromDate
	case toDate != "":
		customerDateLabel = "Until " + toDate
	}

	var reportDateExpr, groupByClause string
	if groupBy == "customer" {
		reportDateExpr = "'' AS report_date"
		groupByClause = "GROUP BY u.id, u.business_name, u.name, u.email, u.phone, u.balance"
	} else {
		reportDateExpr = "DATE_FORMAT(m.created_at, '%Y-%m-%d') AS report_date"
		groupByClause = "GROUP BY DATE_FORMAT(m.created_at, '%Y-%m-%d'), u.id, u.business_name, u.name, u.email, u.phone, u.balance"
	}

	groupedSQL := `
		SELECT
			MAX(m.id) AS id,
			` + reportDateExpr + `,
			u.id AS user_id,
			COALESCE(u.business_name, '') AS business_name,
			COALESCE(u.name, '') AS customer_name,
			COALESCE(u.email, '') AS email,
			COALESCE(u.phone, '') AS phone,
			COALESCE(u.balance, 0) AS balance,
			COUNT(m.id) AS total_sms,
			COALESCE(SUM(CASE WHEN m.status = 'delivered' THEN 1 ELSE 0 END), 0) AS delivered_count,
			COALESCE(SUM(CASE WHEN m.status IN ('failed', 'dlr_failed') THEN 1 ELSE 0 END), 0) AS failed_count,
			COALESCE(SUM(CASE WHEN s.type IN ('alphanumeric', 'shortcode') THEN 1 ELSE 0 END), 0) AS masking_count,
			COALESCE(SUM(CASE WHEN s.type = 'numeric' OR s.type IS NULL THEN 1 ELSE 0 END), 0) AS non_masking_count,
			COALESCE(SUM(m.cost), 0) AS customer_spend,
			COALESCE(SUM(COALESCE(m.operator_cost, 0) + COALESCE(m.primary_dipping_cost, 0)), 0) AS provider_cost,
			(COALESCE(SUM(m.cost), 0) - COALESCE(SUM(COALESCE(m.operator_cost, 0) + COALESCE(m.primary_dipping_cost, 0)), 0)) AS profit,
			MAX(m.created_at) AS last_sms_sent
		FROM messages m
		INNER JOIN users u ON m.user_id = u.id
		LEFT JOIN senders s ON m.sender_id = s.id
		` + where + `
		` + groupByClause

	// 1. Overall summary + total row count
	var totalRows int
	var summary customerReportSummary
	if err := server.db.QueryRow(`
		SELECT
			COUNT(*),
			COUNT(DISTINCT user_id),
			COALESCE(SUM(total_sms), 0),
			COALESCE(SUM(delivered_count), 0),
			COALESCE(SUM(failed_count), 0),
			COALESCE(SUM(masking_count), 0),
			COALESCE(SUM(non_masking_count), 0),
			COALESCE(SUM(customer_spend), 0),
			COALESCE(SUM(provider_cost), 0),
			COALESCE(SUM(profit), 0)
		FROM (`+groupedSQL+`) sub
	`, args...).Scan(
		&totalRows,
		&summary.TotalCompanies,
		&summary.TotalSMS,
		&summary.DeliveredCount,
		&summary.FailedCount,
		&summary.MaskingCount,
		&summary.NonMaskingCount,
		&summary.CustomerSpend,
		&summary.ProviderCost,
		&summary.TotalProfit,
	); err != nil {
		return databaseError(context, err)
	}

	// Distinct customer wallet balance sum across matching customers
	if err := server.db.QueryRow(`
		SELECT COALESCE(SUM(bal), 0)
		FROM (
			SELECT user_id, MAX(balance) AS bal
			FROM (`+groupedSQL+`) sub
			GROUP BY user_id
		) ub
	`, args...).Scan(&summary.TotalBalance); err != nil {
		return databaseError(context, err)
	}

	summary.CustomerSpend = roundTo(summary.CustomerSpend, 2)
	summary.ProviderCost = roundTo(summary.ProviderCost, 2)
	summary.TotalProfit = roundTo(summary.TotalProfit, 2)
	summary.TotalBalance = roundTo(summary.TotalBalance, 2)
	if summary.TotalSMS > 0 {
		summary.DeliveryRate = roundTo(float64(summary.DeliveredCount)/float64(summary.TotalSMS)*100, 1)
		summary.FailureRate = roundTo(float64(summary.FailedCount)/float64(summary.TotalSMS)*100, 1)
	}
	if summary.CustomerSpend > 0 {
		summary.MarginRate = roundTo(summary.TotalProfit/summary.CustomerSpend*100, 1)
	}

	// 2. Sorting & Pagination
	direction := "DESC"
	if strings.EqualFold(context.Query("dir"), "asc") {
		direction = "ASC"
	}
	sortExpr := "report_date " + direction + ", id DESC"
	switch context.Query("sort") {
	case "report_date":
		sortExpr = "report_date " + direction + ", id DESC"
	case "business_name":
		sortExpr = "business_name " + direction + ", id DESC"
	case "customer_name":
		sortExpr = "customer_name " + direction + ", id DESC"
	case "total_sms":
		sortExpr = "total_sms " + direction + ", id DESC"
	case "delivered_count":
		sortExpr = "delivered_count " + direction + ", id DESC"
	case "failed_count":
		sortExpr = "failed_count " + direction + ", id DESC"
	case "masking_count":
		sortExpr = "masking_count " + direction + ", id DESC"
	case "non_masking_count":
		sortExpr = "non_masking_count " + direction + ", id DESC"
	case "customer_spend":
		sortExpr = "customer_spend " + direction + ", id DESC"
	case "provider_cost":
		sortExpr = "provider_cost " + direction + ", id DESC"
	case "profit":
		sortExpr = "profit " + direction + ", id DESC"
	case "balance":
		sortExpr = "balance " + direction + ", id DESC"
	case "last_sms_sent":
		sortExpr = "last_sms_sent " + direction + ", id DESC"
	}

	pageArgs := append(append([]any{}, args...), perPage, (page-1)*perPage)
	rows, err := server.db.Query(`
		SELECT id, report_date, user_id, business_name, customer_name, email, phone, balance,
		       total_sms, delivered_count, failed_count, masking_count, non_masking_count,
		       customer_spend, provider_cost, profit, last_sms_sent
		FROM (`+groupedSQL+`) customer_reports
		ORDER BY `+sortExpr+`
		LIMIT ? OFFSET ?
	`, pageArgs...)
	if err != nil {
		return databaseError(context, err)
	}
	defer rows.Close()

	items := make([]customerReportRow, 0)
	for rows.Next() {
		var item customerReportRow
		var lastSent sql.NullTime
		if err := rows.Scan(
			&item.ID, &item.ReportDate, &item.UserID, &item.BusinessName, &item.CustomerName,
			&item.Email, &item.Phone, &item.Balance,
			&item.TotalSMS, &item.DeliveredCount, &item.FailedCount, &item.MaskingCount, &item.NonMaskingCount,
			&item.CustomerSpend, &item.ProviderCost, &item.Profit, &lastSent,
		); err != nil {
			return databaseError(context, err)
		}
		if groupBy == "customer" {
			item.ReportDate = customerDateLabel
		}
		item.Balance = roundTo(item.Balance, 2)
		item.CustomerSpend = roundTo(item.CustomerSpend, 2)
		item.ProviderCost = roundTo(item.ProviderCost, 2)
		item.Profit = roundTo(item.Profit, 2)
		if lastSent.Valid {
			ts := lastSent.Time.Format(time.RFC3339)
			item.LastSMSSent = &ts
		}
		items = append(items, item)
	}

	effectivePerPage := perPage
	if fetchAll && totalRows > 0 {
		effectivePerPage = totalRows
	}
	lastPage := int(math.Ceil(float64(totalRows) / float64(perPage)))
	if lastPage < 1 {
		lastPage = 1
	}

	return context.JSON(fiber.Map{
		"data":    items,
		"summary": summary,
		"meta": fiber.Map{
			"page":      page,
			"per_page":  effectivePerPage,
			"total":     totalRows,
			"last_page": lastPage,
		},
	})
}

// ============================================================================
// Provider Reports — mirrors App\Filament\Admin\Pages\Reports\ProviderReportsPage
// ============================================================================

type providerReportRow struct {
	ID               int64   `json:"id"`
	Name             string  `json:"name"`
	Driver           string  `json:"driver"`
	TotalMessages    int64   `json:"total_messages"`
	BatchesCount     int64   `json:"batches_count"`
	SentCount        int64   `json:"sent_count"`
	DeliveredCount   int64   `json:"delivered_count"`
	FailedCount      int64   `json:"failed_count"`
	Revenue          float64 `json:"revenue"`
	OperatorCost     float64 `json:"operator_cost"`
	DippingCost      float64 `json:"dipping_cost"`
	TotalExpenditure float64 `json:"total_expenditure"`
	Profit           float64 `json:"profit"`
	ProviderBalance  *string `json:"provider_balance"`
	HealthStatus     string  `json:"health_status"`
	IsEnabled        bool    `json:"is_enabled"`
}

type providerReportSummary struct {
	GatewayCount      int     `json:"gateway_count"`
	TotalMessages     int64   `json:"total_messages"`
	BatchesCount      int64   `json:"batches_count"`
	SentCount         int64   `json:"sent_count"`
	DeliveredCount    int64   `json:"delivered_count"`
	FailedCount       int64   `json:"failed_count"`
	DeliveryRate      float64 `json:"delivery_rate"`
	TotalRevenue      float64 `json:"total_revenue"`
	TotalOperatorCost float64 `json:"total_operator_cost"`
	TotalDippingCost  float64 `json:"total_dipping_cost"`
	TotalExpenditure  float64 `json:"total_expenditure"`
	TotalProfit       float64 `json:"total_profit"`
	MarginRate        float64 `json:"margin_rate"`
}

func (server *Server) reportsProviderOptions(context fiber.Ctx) error {
	type gatewayOpt struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	gateways := make([]gatewayOpt, 0)
	if rows, err := server.db.Query(`SELECT id, name FROM gateways ORDER BY name ASC`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var opt gatewayOpt
			if rows.Scan(&opt.ID, &opt.Name) == nil {
				gateways = append(gateways, opt)
			}
		}
	}
	return context.JSON(fiber.Map{"data": fiber.Map{"gateways": gateways}})
}

func (server *Server) reportsProvider(context fiber.Ctx) error {
	page, perPage, fetchAll := parseReportPagination(context, 25)
	_, _, fromTS, toExclusiveTS := parseReportDateBounds(context.Query("from"), context.Query("to"))

	gatewayIDStr := strings.TrimSpace(context.Query("gateway_id"))
	search := strings.TrimSpace(context.Query("search"))

	msgWhere := "WHERE 1 = 1"
	msgArgs := make([]any, 0, 2)
	if fromTS != "" {
		msgWhere += " AND created_at >= ?"
		msgArgs = append(msgArgs, fromTS)
	}
	if toExclusiveTS != "" {
		msgWhere += " AND created_at < ?"
		msgArgs = append(msgArgs, toExclusiveTS)
	}

	gwWhere := "WHERE 1 = 1"
	gwArgs := make([]any, 0, 3)
	if gatewayIDStr != "" {
		if gid, err := strconv.ParseInt(gatewayIDStr, 10, 64); err == nil && gid > 0 {
			gwWhere += " AND g.id = ?"
			gwArgs = append(gwArgs, gid)
		}
	}
	if search != "" {
		gwWhere += " AND (g.name LIKE ? OR g.driver LIKE ?)"
		term := "%" + search + "%"
		gwArgs = append(gwArgs, term, term)
	}

	baseSQL := `
		SELECT
			g.id,
			g.name,
			COALESCE(g.driver, '') AS driver,
			COALESCE(g.health_status, '') AS health_status,
			g.is_enabled,
			COALESCE(msg_stats.total_messages, 0) AS total_messages,
			COALESCE(msg_stats.batches_count, 0) AS batches_count,
			COALESCE(msg_stats.sent_count, 0) AS sent_count,
			COALESCE(msg_stats.delivered_count, 0) AS delivered_count,
			COALESCE(msg_stats.failed_count, 0) AS failed_count,
			COALESCE(msg_stats.revenue, 0) AS revenue,
			COALESCE(msg_stats.operator_cost, 0) AS operator_cost,
			COALESCE(msg_stats.dipping_cost, 0) AS dipping_cost,
			COALESCE(msg_stats.total_expenditure, 0) AS total_expenditure,
			(COALESCE(msg_stats.revenue, 0) - COALESCE(msg_stats.total_expenditure, 0)) AS profit
		FROM gateways g
		LEFT JOIN (
			SELECT
				gateway_id,
				COUNT(*) AS total_messages,
				COUNT(DISTINCT batch_id) AS batches_count,
				COALESCE(SUM(CASE WHEN status IN ('sent', 'delivered') THEN 1 ELSE 0 END), 0) AS sent_count,
				COALESCE(SUM(CASE WHEN status = 'delivered' THEN 1 ELSE 0 END), 0) AS delivered_count,
				COALESCE(SUM(CASE WHEN status IN ('failed', 'dlr_failed') THEN 1 ELSE 0 END), 0) AS failed_count,
				COALESCE(SUM(CASE WHEN status NOT IN ('failed', 'dlr_failed') THEN COALESCE(cost, 0) ELSE 0 END), 0) AS revenue,
				COALESCE(SUM(CASE WHEN status NOT IN ('failed', 'dlr_failed') THEN COALESCE(operator_cost, 0) ELSE 0 END), 0) AS operator_cost,
				COALESCE(SUM(CASE WHEN status NOT IN ('failed', 'dlr_failed') THEN COALESCE(primary_dipping_cost, 0) ELSE 0 END), 0) AS dipping_cost,
				COALESCE(SUM(CASE WHEN status NOT IN ('failed', 'dlr_failed') THEN COALESCE(operator_cost, 0) + COALESCE(primary_dipping_cost, 0) ELSE 0 END), 0) AS total_expenditure
			FROM messages
			` + msgWhere + `
			GROUP BY gateway_id
		) msg_stats ON g.id = msg_stats.gateway_id
		` + gwWhere

	allArgs := append(append([]any{}, msgArgs...), gwArgs...)

	// 1. Summary totals across all matching gateways
	var summary providerReportSummary
	if err := server.db.QueryRow(`
		SELECT
			COUNT(*),
			COALESCE(SUM(total_messages), 0),
			COALESCE(SUM(batches_count), 0),
			COALESCE(SUM(sent_count), 0),
			COALESCE(SUM(delivered_count), 0),
			COALESCE(SUM(failed_count), 0),
			COALESCE(SUM(revenue), 0),
			COALESCE(SUM(operator_cost), 0),
			COALESCE(SUM(dipping_cost), 0),
			COALESCE(SUM(total_expenditure), 0),
			COALESCE(SUM(profit), 0)
		FROM (`+baseSQL+`) prov
	`, allArgs...).Scan(
		&summary.GatewayCount,
		&summary.TotalMessages,
		&summary.BatchesCount,
		&summary.SentCount,
		&summary.DeliveredCount,
		&summary.FailedCount,
		&summary.TotalRevenue,
		&summary.TotalOperatorCost,
		&summary.TotalDippingCost,
		&summary.TotalExpenditure,
		&summary.TotalProfit,
	); err != nil {
		return databaseError(context, err)
	}

	summary.TotalRevenue = roundTo(summary.TotalRevenue, 2)
	summary.TotalOperatorCost = roundTo(summary.TotalOperatorCost, 2)
	summary.TotalDippingCost = roundTo(summary.TotalDippingCost, 2)
	summary.TotalExpenditure = roundTo(summary.TotalExpenditure, 2)
	summary.TotalProfit = roundTo(summary.TotalProfit, 2)
	if summary.TotalMessages > 0 {
		summary.DeliveryRate = roundTo(float64(summary.DeliveredCount)/float64(summary.TotalMessages)*100, 1)
	}
	if summary.TotalRevenue > 0 {
		summary.MarginRate = roundTo(summary.TotalProfit/summary.TotalRevenue*100, 1)
	}

	// 2. Sorting & Pagination
	direction := "DESC"
	if strings.EqualFold(context.Query("dir"), "asc") {
		direction = "ASC"
	}
	sortExpr := "total_messages " + direction + ", id ASC"
	switch context.Query("sort") {
	case "name":
		sortExpr = "name " + direction + ", id ASC"
	case "driver":
		sortExpr = "driver " + direction + ", id ASC"
	case "total_messages":
		sortExpr = "total_messages " + direction + ", id ASC"
	case "batches_count":
		sortExpr = "batches_count " + direction + ", id ASC"
	case "sent_count":
		sortExpr = "sent_count " + direction + ", id ASC"
	case "delivered_count":
		sortExpr = "delivered_count " + direction + ", id ASC"
	case "failed_count":
		sortExpr = "failed_count " + direction + ", id ASC"
	case "revenue":
		sortExpr = "revenue " + direction + ", id ASC"
	case "operator_cost":
		sortExpr = "operator_cost " + direction + ", id ASC"
	case "dipping_cost":
		sortExpr = "dipping_cost " + direction + ", id ASC"
	case "total_expenditure":
		sortExpr = "total_expenditure " + direction + ", id ASC"
	case "profit":
		sortExpr = "profit " + direction + ", id ASC"
	}

	pageArgs := append(append([]any{}, allArgs...), perPage, (page-1)*perPage)
	rows, err := server.db.Query(`
		SELECT id, name, driver, health_status, is_enabled,
		       total_messages, batches_count, sent_count, delivered_count, failed_count,
		       revenue, operator_cost, dipping_cost, total_expenditure, profit
		FROM (`+baseSQL+`) prov
		ORDER BY `+sortExpr+`
		LIMIT ? OFFSET ?
	`, pageArgs...)
	if err != nil {
		return databaseError(context, err)
	}
	defer rows.Close()

	items := make([]providerReportRow, 0)
	for rows.Next() {
		var item providerReportRow
		if err := rows.Scan(
			&item.ID, &item.Name, &item.Driver, &item.HealthStatus, &item.IsEnabled,
			&item.TotalMessages, &item.BatchesCount, &item.SentCount, &item.DeliveredCount, &item.FailedCount,
			&item.Revenue, &item.OperatorCost, &item.DippingCost, &item.TotalExpenditure, &item.Profit,
		); err != nil {
			return databaseError(context, err)
		}
		item.Revenue = roundTo(item.Revenue, 2)
		item.OperatorCost = roundTo(item.OperatorCost, 2)
		item.DippingCost = roundTo(item.DippingCost, 2)
		item.TotalExpenditure = roundTo(item.TotalExpenditure, 2)
		item.Profit = roundTo(item.Profit, 2)
		items = append(items, item)
	}

	totalRows := summary.GatewayCount
	effectivePerPage := perPage
	if fetchAll && totalRows > 0 {
		effectivePerPage = totalRows
	}
	lastPage := int(math.Ceil(float64(totalRows) / float64(perPage)))
	if lastPage < 1 {
		lastPage = 1
	}

	return context.JSON(fiber.Map{
		"data":    items,
		"summary": summary,
		"meta": fiber.Map{
			"page":      page,
			"per_page":  effectivePerPage,
			"total":     totalRows,
			"last_page": lastPage,
		},
	})
}
