package controllers

import (
	"strings"
	"time"

	"github.com/gatorsigmacoder/fiber-akuntansi/src/app/http/models"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/database"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/utils"
	"github.com/gofiber/fiber/v2"
)

func GetDashboardData(c *fiber.Ctx) error {
	var totalAmount float64
	category := c.Query("category")

	if category == "" {
		return utils.Error(c, fiber.StatusBadRequest, "Category is required", nil, nil)
	}

	cid, err := utils.GetUserData(c, "cid")
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	query := database.DB.Table("accounts").
		Select(`account_categories.name as category,
    expenses.amount,
    expenses.identifier`).
		Joins("JOIN account_categories ON account_categories.id = accounts.account_category_id").
		Joins("JOIN expenses ON expenses.account_id = accounts.id").
		Joins("JOIN users ON users.id = accounts.user_id").
		Group("accounts.id, account_categories.id, expenses.id").
		Where("users.company_id", cid).
		Where("account_categories.name ILIKE ?", "%"+category+"%")

	rows, err := query.Rows()
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}
	defer rows.Close()

	for rows.Next() {
		var category string
		var amount float64
		var identifier string

		if err := rows.Scan(&category, &amount, &identifier); err != nil {
			return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
		}

		if identifier == "kredit" {
			amount *= -1
		}
		totalAmount += amount
	}

	status := "surplus"
	if totalAmount < 0 {
		status = "defisit"
	}

	percentage := 0.0
	if totalAmount != 0 {
		// For example, percentage of surplus/defisit relative to absolute value
		percentage = (totalAmount / (totalAmount + 1e-9)) * 100 // avoid division by zero
	}

	data := map[string]interface{}{
		"total_amount": totalAmount,
		"status":       status,
		"percentage":   percentage,
	}
	return utils.Success(c, fiber.StatusOK, "Success", data, nil)
}

func GetGrafikData(ctx *fiber.Ctx) error {
	var pendapatan []map[string]interface{}
	var beban []map[string]interface{}
	// var kasBank []map[string]interface{}

	// cid, err := utils.GetUserData(ctx, "cid")
	// if err != nil {
	// 	return utils.Error(ctx, fiber.StatusInternalServerError, err.Error(), nil, nil)
	// }

	// Get the date filter from query parameters
	startDate := ctx.Query("start_date") // e.g., "2025-04-01"
	endDate := ctx.Query("end_date")     // e.g., "2025-04-30"

	// Add default time if not provided
	startDateWithTime := startDate
	endDateWithTime := endDate
	if len(startDate) == 10 { // Format: YYYY-MM-DD
		startDateWithTime = startDate + " 00:00:00"
	}
	if len(endDate) == 10 { // Format: YYYY-MM-DD
		endDateWithTime = endDate + " 23:59:59"
	}

	cid, err := utils.GetUserData(ctx, "cid")
	if err != nil {
		return utils.Error(ctx, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	// Group pemasukan by month
	err = database.DB.Model(&models.Record{}).
		Select("TO_CHAR(records.transaction_date, 'YYYY-MM-DD') as date, SUM(expenses.debit) as total_debit, SUM(expenses.kredit) as total_kredit").
		Joins("JOIN expenses on expenses.record_id = records.id").
		Joins("JOIN accounts on accounts.id = expenses.account_id").
		Joins("LEFT JOIN users ON users.id = records.user_id AND expenses.id IS NOT NULL").
		Joins("JOIN account_categories on account_categories.id = accounts.account_category_id").
		Where("records.transaction_date BETWEEN ? AND ? AND (account_categories.value = '41' OR account_categories.value = '42') AND users.company_id = ?", startDateWithTime, endDateWithTime, cid).
		Group("TO_CHAR(records.transaction_date, 'YYYY-MM-DD'), records.id, expenses.id, accounts.id, account_categories.id").
		Scan(&pendapatan).Error
	if err != nil {
		return utils.Error(ctx, fiber.StatusNotFound, err.Error(), nil, nil)
	}

	// Group beban by month
	err = database.DB.Model(&models.Record{}).
		Select("TO_CHAR(records.transaction_date, 'YYYY-MM-DD') as date, SUM(expenses.debit) as total_debit, SUM(expenses.kredit) as total_kredit").
		Joins("JOIN expenses on expenses.record_id = records.id").
		Joins("JOIN accounts on accounts.id = expenses.account_id").
		Joins("LEFT JOIN users ON users.id = records.user_id AND expenses.id IS NOT NULL").
		Joins("JOIN account_categories on account_categories.id = accounts.account_category_id").
		Where("records.transaction_date BETWEEN ? AND ? AND (account_categories.value = '51' OR account_categories.value = '52' OR account_categories.value = '53') AND users.company_id = ?", startDateWithTime, endDateWithTime, cid).
		Group("TO_CHAR(records.transaction_date, 'YYYY-MM-DD'), records.id, expenses.id, accounts.id, account_categories.id").
		Scan(&beban).Error
	if err != nil {
		return utils.Error(ctx, fiber.StatusNotFound, err.Error(), nil, nil)
	}

	// Group pengeluaran by month
	// err = database.DB.Model(&models.Record{}).
	// 	Select("TO_CHAR(records.transaction_date, 'YYYY-MM-DD') as date, SUM(expenses.amount) as total").
	// 	Joins("JOIN expenses on expenses.record_id = records.id").
	// 	Joins("JOIN accounts on accounts.id = expenses.account_id").
	// 	Joins("JOIN account_categories on account_categories.id = accounts.account_category_id").
	// 	Where("records.transaction_date BETWEEN ? AND ? AND account_categories.name = ?", startDateWithTime, endDateWithTime, "Beban").
	// 	Group("TO_CHAR(records.transaction_date, 'YYYY-MM-DD'), records.id, expenses.id, accounts.id, account_categories.id").
	// 	Scan(&beban).Error
	// if err != nil {
	// 	return utils.Error(ctx, fiber.StatusNotFound, err.Error(), nil, nil)
	// }

	// Create a map to store totals by date
	dateMap := make(map[string]map[string]float64)

	// Populate pemasukan totals into the dateMap
	for _, record := range pendapatan {
		date := record["date"].(string)
		totalDebit := record["total_debit"].(float64)
		totalkredit := record["total_kredit"].(float64)
		if _, exists := dateMap[date]; !exists {
			dateMap[date] = map[string]float64{"pendapatan": 0, "beban": 0}
		}
		dateMap[date]["pendapatan"] = totalDebit - totalkredit
	}

	// Populate pemasukan totals into the dateMap
	// for _, record := range kasBank {
	// 	date := record["date"].(string)
	// 	total := record["total"].(float64)
	// 	if _, exists := dateMap[date]; !exists {
	// 		dateMap[date] = map[string]float64{"pendapatan": 0, "kas_bank": 0, "beban": 0}
	// 	}
	// 	dateMap[date]["kas_bank"] = total
	// }

	// Populate pengeluaran totals into the dateMap
	for _, record := range beban {
		date := record["date"].(string)
		totalDebit := record["total_debit"].(float64)
		totalkredit := record["total_kredit"].(float64)
		if _, exists := dateMap[date]; !exists {
			dateMap[date] = map[string]float64{"pendapatan": 0, "beban": 0}
		}
		dateMap[date]["beban"] = totalDebit - totalkredit
	}

	layout := "2006-01-02"

	dateOnlyStart := strings.SplitN(startDate, " ", 2)[0]
	startT, err := time.Parse(layout, dateOnlyStart)
	if err != nil {
		return utils.Error(ctx, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	dateOnlyEnd := strings.SplitN(endDate, " ", 2)[0]
	endT, err := time.Parse(layout, dateOnlyEnd)
	if err != nil {
		return utils.Error(ctx, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}
	// Generate a list of dates within the range
	var dates []string
	for d := startT; !d.After(endT); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format(layout)
		dates = append(dates, dateStr)
		if _, exists := dateMap[dateStr]; !exists {
			dateMap[dateStr] = map[string]float64{"pendapatan": 0, "beban": 0}
		}
	}

	// Prepare the totals for pemasukan and pengeluaran
	var pendapatanTotals []float64
	var bebanTotals []float64
	for _, date := range dates {
		pendapatanTotals = append(pendapatanTotals, dateMap[date]["pendapatan"])
		bebanTotals = append(bebanTotals, dateMap[date]["beban"])
	}

	// Prepare the response data
	data := map[string]interface{}{
		"dates":      dates,
		"pendapatan": pendapatanTotals,
		"beban":      bebanTotals,
	}

	return utils.Success(ctx, fiber.StatusOK, "Grafik data retrieved successfully", data, nil)
}

func SaldoDashboard(c *fiber.Ctx) error {
	var saldo []map[string]interface{}

	cid, err := utils.GetUserData(c, "cid")
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	err = database.DB.Model(&models.Account{}).
		Select("accounts.name as account_name, accounts.account_code, SUM(expenses.debit) as total_debit, SUM(expenses.kredit) as total_kredit").
		Joins("JOIN expenses ON expenses.account_id = accounts.id").
		Joins("JOIN records ON records.id = expenses.record_id").
		Joins("JOIN users ON users.id = records.user_id").
		Where("users.company_id = ? AND (accounts.name = 'Kas & Bank' OR accounts.name = 'Petty Cash')", cid).
		Group("accounts.id").
		Scan(&saldo).Error

	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}
	var sumDebit, sumKredit float64
	for _, row := range saldo {
		if v, ok := row["total_debit"].(float64); ok {
			sumDebit += v
		} else if v, ok := row["total_debit"].(int64); ok {
			sumDebit += float64(v)
		}
		if v, ok := row["total_kredit"].(float64); ok {
			sumKredit += v
		} else if v, ok := row["total_kredit"].(int64); ok {
			sumKredit += float64(v)
		}
	}

	data := map[string]interface{}{
		"total_debit":  sumDebit,
		"total_kredit": sumKredit,
		"saldo":        sumDebit - sumKredit,
	}
	return utils.Success(c, fiber.StatusOK, "Ok", saldo, data)
}

func MyReimburses(c *fiber.Ctx) error {
	var reimburseTotal map[string]interface{}

	sub, err := utils.GetUserData(c, "sub")
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	err = database.DB.Model(&models.Reimburse{}).
		Select("SUM(amount) as total_reimburse").
		Where("user_id = ? AND status = ?", sub, "approved").
		Scan(&reimburseTotal).
		Error
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "OK", reimburseTotal, nil)
}

func TotalUsers(c *fiber.Ctx) error {
	var totalUsers map[string]interface{}
	err := database.DB.Model(&models.User{}).
		Select("COUNT(id) as total_users").
		Scan(&totalUsers).
		Error
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}
	return utils.Success(c, fiber.StatusOK, "Ok", totalUsers, nil)
}

func TotalCompany(c *fiber.Ctx) error {
	var totalCompany map[string]interface{}

	err := database.DB.Model(&models.Company{}).
		Select("COUNT(id) as total_company").
		Scan(&totalCompany).
		Error

	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "Ok", totalCompany, nil)
}
