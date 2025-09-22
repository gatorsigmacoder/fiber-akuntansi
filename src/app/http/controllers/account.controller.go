package controllers

import (
	"log"
	"sort"

	"github.com/gatorsigmacoder/fiber-akuntansi/src/app/http/models"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/database"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/utils"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func GetAccount(c *fiber.Ctx) error {
	var accounts []map[string]interface{}
	var totalDatas int64

	page := c.QueryInt("page", 1)
	per_page := c.QueryInt("per_page", 10)
	offset := (page - 1) * per_page
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	cid, err := utils.GetUserData(c, "cid")
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	// Filter by name if provided
	nameFilter := c.Query("name")
	query := database.DB.Table("accounts").
		Select(`
            accounts.*,
			records.reference,
			records.transaction_number,
			records.created_at as record_created_at,
			account_categories.name as category,	
            expenses.id AS expense_id,
            expenses.account_id AS expense_account_id,
            expenses.description AS expense_description,
            expenses.debit AS expense_debit,
            expenses.kredit AS expense_kredit,
            expenses.is_saldo_awal AS expense_is_saldo_awal
        `).
		Joins("LEFT JOIN account_categories ON account_categories.id = accounts.account_category_id").
		Joins(`LEFT JOIN expenses ON expenses.account_id = accounts.id AND 
        (expenses.id IS NULL OR 
         (SELECT company_id FROM users 
          JOIN records ON records.id = expenses.record_id 
          WHERE users.id = records.user_id) = ?)`, cid).
		Joins("LEFT JOIN records ON records.id = expenses.record_id").
		Joins("LEFT JOIN users ON users.id = records.user_id").
		Where("accounts.company_id = ? OR accounts.company_id IS NULL", cid).
		Group("accounts.id, expenses.id, records.id, account_categories.id")

	if nameFilter != "" {
		query = query.Where("accounts.name ILIKE ?", "%"+nameFilter+"%") // ILIKE for case-insensitive search
	}

	if startDate != "" && endDate != "" {
		startDate += " 00:00:00"
		endDate += " 23:59:59"
		query = query.Where("records.created_at BETWEEN ? AND ?", startDate, endDate)
	} else if startDate != "" {
		startDate += " 00:00:00"
		query = query.Where("records.created_at >= ?", startDate)
	} else if endDate != "" {
		endDate += " 23:59:59"
		query = query.Where("records.created_at <= ?", endDate)
	}

	// Fetch accounts with joined expenses
	rows, err := query.Order("name ASC").Rows()
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}
	defer rows.Close()

	// Dynamically map the rows to a slice of maps
	accountMap := make(map[string]map[string]interface{})
	columns, _ := rows.Columns()

	for rows.Next() {
		row := make(map[string]interface{})
		columnPointers := make([]interface{}, len(columns))

		for i := range columns {
			var value interface{}
			columnPointers[i] = &value
		}

		if err := rows.Scan(columnPointers...); err != nil {
			return utils.Error(c, fiber.StatusInternalServerError, "Failed to scan row: "+err.Error(), nil, nil)
		}

		for i, colName := range columns {
			row[colName] = *(columnPointers[i].(*interface{}))
		}

		// Group expenses under their respective accounts
		accountID := row["id"].(string)
		if _, exists := accountMap[accountID]; !exists {
			accountMap[accountID] = row
			accountMap[accountID]["balance"] = 0.0
			accountMap[accountID]["credit_total"] = 0.0
			accountMap[accountID]["debit_total"] = 0.0
			accountMap[accountID]["expenses"] = []map[string]interface{}{}
		}

		expenseDebit := row["expense_debit"]
		expenseKredit := row["expense_kredit"]
		// expenseRunningBalance := 0.0
		if expenseDebit != nil {
			amount := expenseDebit.(float64)
			accountMap[accountID]["balance"] = accountMap[accountID]["balance"].(float64) + amount
		}

		if expenseKredit != nil {
			amount := expenseKredit.(float64)
			amount *= -1 // Convert kredit to negative for balance calculation
			accountMap[accountID]["balance"] = accountMap[accountID]["balance"].(float64) + amount
		}

		// Add expense details to the "expenses" array
		expense := map[string]interface{}{
			"id":                 row["expense_id"],
			"account_id":         row["expense_account_id"],
			"description":        row["expense_description"],
			"debit":              row["expense_debit"],
			"kredit":             row["expense_kredit"],
			"identifier":         row["expense_identifier"],
			"is_saldo_awal":      row["expense_is_saldo_awal"],
			"reference":          row["reference"],
			"created_at":         row["record_created_at"],
			"transaction_number": row["transaction_number"],
			"saldo_berjalan":     0.0, // Initialize saldo berjalan for this expense
		}
		accountMap[accountID]["expenses"] = append(accountMap[accountID]["expenses"].([]map[string]interface{}), expense)
	}

	// Sort expenses and calculate saldo berjalan
	for _, account := range accountMap {
		expenses := account["expenses"].([]map[string]interface{})
		sortedExpenses := make([]map[string]interface{}, 0)
		saldoAwalDebit := 0.0
		saldoAwalKredit := 0.0

		// Add expenses with is_saldo_awal = 1 first
		for _, expense := range expenses {
			if expense["is_saldo_awal"] == "1" {
				if expense["debit"] != 0.0 {
					saldoAwalDebit = expense["debit"].(float64)
				}

				if expense["kredit"] != 0.0 {
					saldoAwalKredit = expense["kredit"].(float64)
				}
				sortedExpenses = append(sortedExpenses, expense)
			}
		}

		// Add the remaining expenses
		for _, expense := range expenses {
			if expense["is_saldo_awal"] != "1" {
				sortedExpenses = append(sortedExpenses, expense)
			}
		}

		// Calculate saldo berjalan
		runningBalance := 0.0
		kreditBalance := 0.0
		debitBalance := 0.0
		for _, expense := range sortedExpenses {
			var amount float64
			if expense["debit"] != nil {
				amount = expense["debit"].(float64)
				runningBalance = runningBalance + amount
				debitBalance += amount
			}

			if expense["kredit"] != nil {
				amount = expense["kredit"].(float64) // Safely convert to float
				runningBalance = runningBalance + (-1 * amount)
				kreditBalance += amount
			}

			expense["saldo_berjalan"] = runningBalance // Update saldo berjalan for this expense
		}

		account["expenses"] = sortedExpenses
		account["credit_total"] = kreditBalance
		account["debit_total"] = debitBalance
		account["running_balance_total"] = runningBalance
		account["saldo_awal_debit"] = saldoAwalDebit
		account["saldo_awal_kredit"] = saldoAwalKredit

		delete(account, "expense_account_id")
		delete(account, "expense_amount")
		delete(account, "expense_description")
		delete(account, "expense_id")
		delete(account, "expense_identifier")
		delete(account, "expense_is_saldo_awal")
		delete(account, "reference")
	}

	// Convert the map to a slice of accounts
	for _, account := range accountMap {
		accounts = append(accounts, account)
	}
	// sort.Slice(accounts, func(i, j int) bool {
	// 	// Parse created_at as time.Time, fallback to string compare if needed
	// 	createdAtI, _ := accounts[i]["created_at"].(time.Time)
	// 	createdAtJ, _ := accounts[j]["created_at"].(time.Time)
	// 	if !createdAtI.IsZero() && !createdAtJ.IsZero() {
	// 		return createdAtI.Before(createdAtJ)
	// 	}
	// 	// fallback: compare as string
	// 	return accounts[i]["created_at"].(string) < accounts[j]["created_at"].(string)
	// })

	// database.DB.Raw("SELECT COUNT(*) FROM accounts").Scan(&totalDatas)
	sort.Slice(accounts, func(i, j int) bool {
		ni, ok1 := accounts[i]["account_code"].(string)
		nj, ok2 := accounts[j]["account_code"].(string)
		if !ok1 || !ok2 {
			return ok1
		}
		return ni < nj
	})

	totalDatas = int64(len(accounts))
	start := offset
	end := offset + per_page
	log.Printf("account length : %d, start : %d", len(accounts), start)
	if start > len(accounts) {
		start = len(accounts)
	}
	if end > len(accounts) {
		end = len(accounts)
	}
	paginatedAccounts := accounts[start:end]
	// Prepare paginated response
	data := utils.PaginationResponse(paginatedAccounts, totalDatas, page, per_page)

	return utils.Success(c, fiber.StatusOK, "OK", data, nil)
}

func GetAccountList(c *fiber.Ctx) error {
	var accounts []*models.Account

	cid, err := utils.GetUserData(c, "cid")
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	nameFilter := c.Query("name")
	query := database.DB.Model(&models.Account{}).
		// Joins("Join users ON users.id = accounts.user_id").
		Where("company_id = ? OR company_id is NULL", cid)

	if nameFilter != "" {
		query = query.Where("name ILIKE ?", "%"+nameFilter+"%") // ILIKE for case-insensitive search
	}

	if err := query.Find(&accounts).Error; err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Something wrong", nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "OK", accounts, nil)
}

func CreateAccount(c *fiber.Ctx) error {
	account := new(models.Account)

	if err := c.BodyParser(account); err != nil {
		return utils.Error(c, fiber.StatusUnprocessableEntity, "Invalid request body", err.Error(), nil)
	}

	// Validation
	validate := validator.New()
	errValidate := validate.Struct(account)
	if errValidate != nil {
		return utils.Error(c, fiber.StatusBadRequest, "failed to validate", errValidate.Error(), nil)
	}

	newAccount := models.Account{
		CompanyID:         account.CompanyID,
		Name:              account.Name,
		AccountCode:       account.AccountCode,
		AccountCategoryID: account.AccountCategoryID,
	}

	if result := database.DB.Debug().Create(&newAccount); result.Error != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Failed to create account", result.Error.Error(), nil)
	}

	return utils.Success(c, fiber.StatusCreated, "Success created new account", newAccount, nil)
}

func UpdateAccount(c *fiber.Ctx) error {
	account := new(models.Account)

	if err := c.BodyParser(account); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(err.Error())
	}

	id := c.Params("id")

	data := map[string]interface{}{
		"name":                account.Name,
		"account_code":        account.AccountCode,
		"account_category_id": account.AccountCategoryID,
	}
	result := database.DB.Debug().Model(&models.Account{}).Where("id = ?", id).Updates(data)
	if result.Error != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Failed to updated account", result.Error.Error(), nil)
	}

	return utils.Success(c, fiber.StatusCreated, "Success updated account", data, nil)
}

func GetAccountById(c *fiber.Ctx) error {
	var account models.Account

	id := c.Params("id")
	result := database.DB.Debug().Where("id = ?", id).First(&account)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			// Handle case where user is not found
			return utils.Error(c, fiber.StatusNotFound, "Account not found", nil, nil)
		}

		return utils.Error(c, fiber.StatusBadRequest, "Account not found", nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "Ok", account, nil)
}

func DeleteAccount(c *fiber.Ctx) error {
	account := new(models.Account)

	id := c.Params("id")

	result := database.DB.Debug().Where("id = ?", id).Delete(&account)

	if result.RowsAffected == 0 {
		return utils.Error(c, fiber.StatusNotFound, "Account not found", nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "Delete account successfully", nil, nil)
}
