package controllers

import (
	"fmt"
	"sort"
	"time"

	"github.com/gatorsigmacoder/fiber-akuntansi/src/database"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/utils"
	"github.com/gofiber/fiber/v2"
)

func BukuBesar(c *fiber.Ctx) error {
	var accounts []map[string]interface{}
	var totalDebit float64
	var totalKredit float64
	// var totalDatas int64

	// page := c.QueryInt("page", 1)
	// per_page := c.QueryInt("per_page", 10)
	// offset := (page - 1) * per_page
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
		Joins("LEFT JOIN expenses ON expenses.account_id = accounts.id").
		Joins("LEFT JOIN records ON records.id = expenses.record_id").
		Joins("LEFT JOIN users ON users.id = records.user_id AND expenses.id IS NOT NULL").
		Where("(accounts.company_id = ? OR accounts.company_id IS NULL)", cid).
		Where("users.company_id = ?", cid).
		Where("records.id IS NOT NULL").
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
	rows, err := query.Order("accounts.name ASC").Rows()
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
	var firstDebit float64
	var firstKredit float64
	var firstRunningBalance float64
	for _, account := range accountMap {
		expenses := account["expenses"].([]map[string]interface{})
		sortedExpenses := make([]map[string]interface{}, 0)

		// Add expenses with is_saldo_awal = 1 first
		for _, expense := range expenses {
			if expense["is_saldo_awal"] == "1" {
				if expense["debit"] != nil {
					firstDebit = expense["debit"].(float64)
				} else {
					firstDebit = 0.0
				}

				if expense["kredit"] != nil {
					firstKredit = expense["kredit"].(float64)
				} else {
					firstKredit = 0.0
				}

				firstRunningBalance = firstDebit - firstKredit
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
		account["first_debit"] = firstDebit
		account["first_kredit"] = firstKredit
		account["first_running_balance"] = firstRunningBalance
		totalDebit += debitBalance
		totalKredit += kreditBalance

		delete(account, "expense_account_id")
		delete(account, "expense_amount")
		delete(account, "expense_description")
		delete(account, "expense_id")
		delete(account, "expense_identifier")
		delete(account, "expense_is_saldo_awal")
		delete(account, "reference")
		firstDebit = 0.0
		firstKredit = 0.0
		firstRunningBalance = 0.0
	}

	// Convert the map to a slice of accounts
	for _, account := range accountMap {
		accounts = append(accounts, account)
	}

	sort.Slice(accounts, func(i, j int) bool {
		ni, ok1 := accounts[i]["name"].(string)
		nj, ok2 := accounts[j]["name"].(string)
		if !ok1 || !ok2 {
			return ok1
		}
		return ni < nj
	})

	// totalDatas = int64(len(accounts))
	// start := offset
	// end := offset + per_page
	// log.Printf("account length : %d, start : %d", len(accounts), start)
	// if start > len(accounts) {
	// 	start = len(accounts)
	// }
	// if end > len(accounts) {
	// 	end = len(accounts)
	// }
	// paginatedAccounts := accounts[start:end]
	// Prepare paginated response
	// data := utils.PaginationResponse(accounts, totalDatas, page, per_page)
	data := map[string]interface{}{
		"total_debit":  totalDebit,
		"total_kredit": totalKredit,
	}

	return utils.Success(c, fiber.StatusOK, "OK", accounts, data)
}

func Neraca(c *fiber.Ctx) error {
	neracaData := map[string]interface{}{
		"assets": map[string]interface{}{
			"asset_lancar": map[string]interface{}{
				"accounts": []map[string]interface{}{},
				"total":    0.0,
			},
			"fixed_assets": map[string]interface{}{
				"accounts": []map[string]interface{}{},
				"total":    0.0,
			},
			"depreciation": map[string]interface{}{
				"accounts": []map[string]interface{}{},
				"total":    0.0,
			},
			"other_assets": map[string]interface{}{
				"accounts": []map[string]interface{}{},
				"total":    0.0,
			},
			"total_assets": 0.0,
			// Add more categories as needed
		},
		"liabilities": map[string]interface{}{
			"perubahan_modal": map[string]interface{}{
				"accounts": []map[string]interface{}{},
				"total":    0.0,
			},
			"total_liabilities": 0.0,
		},
		// Add liabilities, equity, etc. if needed
	}

	// Convert the map to a slice of accounts
	accountMap, err := reportQuery(c)
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	for _, account := range accountMap {
		accountCode, _ := account["account_code"].(string)
		firstTwo := ""
		if len(accountCode) >= 2 {
			firstTwo = accountCode[:2]
		}
		switch firstTwo {
		case "11":
			//mapping data aset lancar
			neracaData["assets"].(map[string]interface{})["asset_lancar"].(map[string]interface{})["accounts"] = append(
				neracaData["assets"].(map[string]interface{})["asset_lancar"].(map[string]interface{})["accounts"].([]map[string]interface{}), account)

			//jumlahkan total aset lancar
			neracaData["assets"].(map[string]interface{})["asset_lancar"].(map[string]interface{})["total"] = neracaData["assets"].(map[string]interface{})["asset_lancar"].(map[string]interface{})["total"].(float64) + account["running_balance_total"].(float64)

			//jumlahkan total aset
			neracaData["assets"].(map[string]interface{})["total_assets"] = neracaData["assets"].(map[string]interface{})["total_assets"].(float64) + account["running_balance_total"].(float64)
		case "12":
			thirdChar := accountCode[2:3]
			switch thirdChar {
			case "2":
				//mapping data aset lancar
				neracaData["assets"].(map[string]interface{})["depreciation"].(map[string]interface{})["accounts"] = append(
					neracaData["assets"].(map[string]interface{})["depreciation"].(map[string]interface{})["accounts"].([]map[string]interface{}), account)

				//jumlahkan total penyusutan
				neracaData["assets"].(map[string]interface{})["depreciation"].(map[string]interface{})["total"] = neracaData["assets"].(map[string]interface{})["depreciation"].(map[string]interface{})["total"].(float64) + account["running_balance_total"].(float64)

				//jumlahkan total aset
				neracaData["assets"].(map[string]interface{})["total_assets"] = neracaData["assets"].(map[string]interface{})["total_assets"].(float64) + account["running_balance_total"].(float64)
			default:
				//mapping data aset tetap
				neracaData["assets"].(map[string]interface{})["fixed_assets"].(map[string]interface{})["accounts"] = append(
					neracaData["assets"].(map[string]interface{})["fixed_assets"].(map[string]interface{})["accounts"].([]map[string]interface{}), account)

				//jumlahkan total aset tetap
				neracaData["assets"].(map[string]interface{})["fixed_assets"].(map[string]interface{})["total"] = neracaData["assets"].(map[string]interface{})["fixed_assets"].(map[string]interface{})["total"].(float64) + account["running_balance_total"].(float64)

				//jumlahkan total aset
				neracaData["assets"].(map[string]interface{})["total_assets"] = neracaData["assets"].(map[string]interface{})["total_assets"].(float64) + account["running_balance_total"].(float64)
			}
		case "13":
			//mapping data aset lainnya
			neracaData["assets"].(map[string]interface{})["other_assets"].(map[string]interface{})["accounts"] = append(
				neracaData["assets"].(map[string]interface{})["other_assets"].(map[string]interface{})["accounts"].([]map[string]interface{}), account)

			//jumlahkan total aset lainnya
			neracaData["assets"].(map[string]interface{})["other_assets"].(map[string]interface{})["total"] = neracaData["assets"].(map[string]interface{})["other_assets"].(map[string]interface{})["total"].(float64) + account["running_balance_total"].(float64)

			//jumlahkan total aset
			neracaData["assets"].(map[string]interface{})["total_assets"] = neracaData["assets"].(map[string]interface{})["total_assets"].(float64) + account["running_balance_total"].(float64)
		case "31":
			//mapping data perubahan modal
			neracaData["liabilities"].(map[string]interface{})["perubahan_modal"].(map[string]interface{})["accounts"] = append(
				neracaData["liabilities"].(map[string]interface{})["perubahan_modal"].(map[string]interface{})["accounts"].([]map[string]interface{}), account)

			//jumlahkan total perubahan modal
			neracaData["liabilities"].(map[string]interface{})["perubahan_modal"].(map[string]interface{})["total"] = neracaData["liabilities"].(map[string]interface{})["perubahan_modal"].(map[string]interface{})["total"].(float64) + account["running_balance_total"].(float64)

			//jumlahkan total aset
			neracaData["liabilities"].(map[string]interface{})["total_liabilities"] = neracaData["liabilities"].(map[string]interface{})["total_liabilities"].(float64) + account["running_balance_total"].(float64)
		}
	}

	return utils.Success(c, fiber.StatusOK, "OK", neracaData, nil)
}

func LabaRugi(c *fiber.Ctx) error {
	labaRugiData := map[string]interface{}{
		"pendapatan": map[string]interface{}{
			"penjualan": map[string]interface{}{
				"accounts": []map[string]interface{}{},
				"total":    0.0,
			},
			"penghasilan_lain": map[string]interface{}{
				"accounts": []map[string]interface{}{},
				"total":    0.0,
			},
			"total_pendapatan": 0.0,
			// Add more categories as needed
		},
		"biaya_operasional": map[string]interface{}{
			"biaya_operasional": map[string]interface{}{
				"accounts": []map[string]interface{}{},
				"total":    0.0,
			},
			"biaya_lain": map[string]interface{}{
				"accounts": []map[string]interface{}{},
				"total":    0.0,
			},
			"total_biaya": 0.0,
		},
		// Add liabilities, equity, etc. if needed
	}
	var labaBersih float64

	// Convert the map to a slice of accounts
	accountMap, err := reportQuery(c)
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	for _, account := range accountMap {
		accountCode, _ := account["account_code"].(string)
		firstTwo := ""
		if len(accountCode) >= 2 {
			firstTwo = accountCode[:2]
		}
		switch firstTwo {
		case "41":
			//mapping data pendapatan penjualan
			labaRugiData["pendapatan"].(map[string]interface{})["penjualan"].(map[string]interface{})["accounts"] = append(
				labaRugiData["pendapatan"].(map[string]interface{})["penjualan"].(map[string]interface{})["accounts"].([]map[string]interface{}), account)

			//jumlahkan total pendapatan penjualan
			labaRugiData["pendapatan"].(map[string]interface{})["penjualan"].(map[string]interface{})["total"] = labaRugiData["pendapatan"].(map[string]interface{})["penjualan"].(map[string]interface{})["total"].(float64) + account["running_balance_total"].(float64)

			//jumlahkan total pendapatan
			labaRugiData["pendapatan"].(map[string]interface{})["total_pendapatan"] = labaRugiData["pendapatan"].(map[string]interface{})["total_pendapatan"].(float64) + account["running_balance_total"].(float64)
		case "42":
			//mapping data pendapatan penghasilan lain
			labaRugiData["pendapatan"].(map[string]interface{})["penghasilan_lain"].(map[string]interface{})["accounts"] = append(
				labaRugiData["pendapatan"].(map[string]interface{})["penghasilan_lain"].(map[string]interface{})["accounts"].([]map[string]interface{}), account)

			//jumlahkan total pendapatan penjualan
			labaRugiData["pendapatan"].(map[string]interface{})["penghasilan_lain"].(map[string]interface{})["total"] = labaRugiData["pendapatan"].(map[string]interface{})["penghasilan_lain"].(map[string]interface{})["total"].(float64) + account["running_balance_total"].(float64)

			//jumlahkan total pendapatan
			labaRugiData["pendapatan"].(map[string]interface{})["total_pendapatan"] = labaRugiData["pendapatan"].(map[string]interface{})["total_pendapatan"].(float64) + account["running_balance_total"].(float64)
		case "51", "52":
			//mapping data biaya operasional
			labaRugiData["biaya_operasional"].(map[string]interface{})["biaya_operasional"].(map[string]interface{})["accounts"] = append(
				labaRugiData["biaya_operasional"].(map[string]interface{})["biaya_operasional"].(map[string]interface{})["accounts"].([]map[string]interface{}), account)

			//jumlahkan total biaya operasional -> biaya operasional
			labaRugiData["biaya_operasional"].(map[string]interface{})["biaya_operasional"].(map[string]interface{})["total"] = labaRugiData["biaya_operasional"].(map[string]interface{})["biaya_operasional"].(map[string]interface{})["total"].(float64) + account["running_balance_total"].(float64)

			//jumlahkan total biaya operasional
			labaRugiData["biaya_operasional"].(map[string]interface{})["total_biaya"] = labaRugiData["biaya_operasional"].(map[string]interface{})["total_biaya"].(float64) + account["running_balance_total"].(float64)
		case "53":
			//mapping data biaya lain
			labaRugiData["biaya_operasional"].(map[string]interface{})["biaya_lain"].(map[string]interface{})["accounts"] = append(
				labaRugiData["biaya_operasional"].(map[string]interface{})["biaya_lain"].(map[string]interface{})["accounts"].([]map[string]interface{}), account)

			//jumlahkan total biaya operasional -> biaya lain
			labaRugiData["biaya_operasional"].(map[string]interface{})["biaya_lain"].(map[string]interface{})["total"] = labaRugiData["biaya_operasional"].(map[string]interface{})["biaya_lain"].(map[string]interface{})["total"].(float64) + account["running_balance_total"].(float64)

			//jumlahkan total biaya operasional
			labaRugiData["biaya_operasional"].(map[string]interface{})["total_biaya"] = labaRugiData["biaya_operasional"].(map[string]interface{})["total_biaya"].(float64) + account["running_balance_total"].(float64)
		}
	}

	labaBersih = labaRugiData["pendapatan"].(map[string]interface{})["total_pendapatan"].(float64) - labaRugiData["biaya_operasional"].(map[string]interface{})["total_biaya"].(float64)
	metaData := map[string]interface{}{
		"laba_bersih": labaBersih,
	}

	return utils.Success(c, fiber.StatusOK, "OK", labaRugiData, metaData)
}

func PerubahanModal(c *fiber.Ctx) error {
	perubahanModalData := map[string]interface{}{
		"pendapatan": map[string]interface{}{
			"total_pendapatan": 0.0,
		},
		"biaya_operasional": map[string]interface{}{
			"total_biaya": 0.0,
		},
		"modal_awal": 0.0,
		// Add liabilities, equity, etc. if needed
	}

	// Convert the map to a slice of accounts
	accountMap, err := reportQuery(c)
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	fmt.Printf("%+v\n", accountMap)

	for _, account := range accountMap {
		accountCode, _ := account["account_code"].(string)
		firstTwo := ""
		if len(accountCode) >= 2 {
			firstTwo = accountCode[:2]
		}
		switch firstTwo {
		case "31":
			//masukan modal
			perubahanModalData["modal_awal"] = perubahanModalData["modal_awal"].(float64) + account["running_balance_total"].(float64)
		case "41":
			//jumlahkan total pendapatan
			perubahanModalData["pendapatan"].(map[string]interface{})["total_pendapatan"] = perubahanModalData["pendapatan"].(map[string]interface{})["total_pendapatan"].(float64) + account["running_balance_total"].(float64)
		case "42":
			//jumlahkan total pendapatan
			perubahanModalData["pendapatan"].(map[string]interface{})["total_pendapatan"] = perubahanModalData["pendapatan"].(map[string]interface{})["total_pendapatan"].(float64) + account["running_balance_total"].(float64)
		case "51", "52":
			//jumlahkan total biaya operasional
			perubahanModalData["biaya_operasional"].(map[string]interface{})["total_biaya"] = perubahanModalData["biaya_operasional"].(map[string]interface{})["total_biaya"].(float64) + account["running_balance_total"].(float64)
		case "53":
			//jumlahkan total biaya operasional
			perubahanModalData["biaya_operasional"].(map[string]interface{})["total_biaya"] = perubahanModalData["biaya_operasional"].(map[string]interface{})["total_biaya"].(float64) + account["running_balance_total"].(float64)
		}
	}

	return utils.Success(c, fiber.StatusOK, "OK", perubahanModalData, nil)
}

func TrialBalance(c *fiber.Ctx) error {
	TrialBalanceData := map[string]interface{}{
		"aset_lancar": map[string]interface{}{
			"accounts": []map[string]interface{}{},
		},
		"aset_tetap": map[string]interface{}{
			"accounts": []map[string]interface{}{},
		},
		"aset_lainnya": map[string]interface{}{
			"accounts": []map[string]interface{}{},
		},
		"kj_pendek": map[string]interface{}{
			"accounts": []map[string]interface{}{},
		},
		"kj_panjang": map[string]interface{}{
			"accounts": []map[string]interface{}{},
		},
		"ekuitas": map[string]interface{}{
			"accounts": []map[string]interface{}{},
		},
		"pendapatan": map[string]interface{}{
			"accounts": []map[string]interface{}{},
		},
		"pendapatan_lainnya": map[string]interface{}{
			"accounts": []map[string]interface{}{},
		},
		"beban": map[string]interface{}{
			"accounts": []map[string]interface{}{},
		},
		"beban_lainnya": map[string]interface{}{
			"accounts": []map[string]interface{}{},
		},
		"total": map[string]interface{}{
			"saldo_awal": map[string]interface{}{
				"total_debit":  0.0,
				"total_kredit": 0.0,
			},
			"saldo_pergerakan": map[string]interface{}{
				"total_debit":  0.0,
				"total_kredit": 0.0,
			},
			"saldo_akhir": map[string]interface{}{
				"total_debit":  0.0,
				"total_kredit": 0.0,
			},
		},
	}

	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	cid, err := utils.GetUserData(c, "cid")
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	layout := "2006-01-02 15:04:05"
	var sd, ed *time.Time

	if startDate != "" {
		t, err := time.Parse(layout, startDate+" 00:00:00")
		if err != nil {
			return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
		}
		sd = &t
	}
	if endDate != "" {
		t, err := time.Parse(layout, endDate+" 23:59:59")
		if err != nil {
			return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
		}
		ed = &t
	}

	query := database.DB.Table("accounts").
		Select(`
            accounts.*,
			records.created_at AS records_created_at,
            expenses.debit AS expense_debit,
            expenses.kredit AS expense_kredit,
            expenses.is_saldo_awal AS expense_is_saldo_awal
        `).
		Joins("LEFT JOIN expenses ON expenses.account_id = accounts.id").
		Joins("LEFT JOIN records ON records.id = expenses.record_id").
		Joins("LEFT JOIN users ON users.id = records.user_id AND expenses.id IS NOT NULL").
		Where("(accounts.company_id = ? OR accounts.company_id IS NULL) AND (expenses.id IS NULL OR users.company_id = ?)", cid, cid).
		Group("accounts.id, expenses.id, records.id")

	// Fetch accounts with joined expenses
	rows, err := query.Rows()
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
			return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
		}

		for i, colName := range columns {
			row[colName] = *(columnPointers[i].(*interface{}))
		}

		accountID := row["id"].(string)
		if _, exists := accountMap[accountID]; !exists {
			accountMap[accountID] = row
			accountMap[accountID]["expenses"] = []map[string]interface{}{}
		}

		accountMap[accountID]["expenses"] = append(
			accountMap[accountID]["expenses"].([]map[string]interface{}),
			map[string]interface{}{
				"debit":          row["expense_debit"],
				"kredit":         row["expense_kredit"],
				"is_saldo_awal":  row["expense_is_saldo_awal"],
				"saldo_berjalan": 0.0,
			},
		)
	}

	for _, account := range accountMap {
		recCreated, ok := account["records_created_at"].(time.Time)
		var runningBalanceKredit float64
		var runningBalanceDebit float64
		var saldoAwalKredit float64
		var saldoAwalDebit float64
		expenses := account["expenses"].([]map[string]interface{})

		for _, expense := range expenses {
			if ok || !recCreated.IsZero() {
				if (sd == nil || !recCreated.Before(*sd)) && (ed == nil || !recCreated.After(*ed)) {
					if expense["is_saldo_awal"] != "0" {
						if expense["debit"] != nil {
							amount := expense["debit"].(float64)
							saldoAwalDebit += amount
						}
						if expense["kredit"] != nil {
							amount := expense["kredit"].(float64)
							saldoAwalKredit += amount
						}
					} else {
						if expense["debit"] != nil {
							amount := expense["debit"].(float64)
							runningBalanceDebit += amount
						}
						if expense["kredit"] != nil {
							amount := expense["kredit"].(float64)
							runningBalanceKredit += amount
						}
					}
				} else {
					runningBalanceDebit += 0
					runningBalanceKredit += 0
					saldoAwalDebit += 0
					saldoAwalKredit += 0
				}
			} else {
				runningBalanceDebit += 0
				runningBalanceKredit += 0
				saldoAwalDebit += 0
				saldoAwalKredit += 0
			}
		}

		account["saldo_awal"] = map[string]interface{}{}
		account["saldo_awal"] = map[string]interface{}{
			"total_debit":  saldoAwalDebit,
			"total_kredit": saldoAwalKredit,
		}

		account["saldo_pergerakan"] = map[string]interface{}{}
		account["saldo_pergerakan"] = map[string]interface{}{
			"total_debit":  runningBalanceDebit,
			"total_kredit": runningBalanceKredit,
		}

		allDebit := saldoAwalDebit + runningBalanceDebit
		allKredit := saldoAwalKredit + runningBalanceKredit
		saldoAkhir := allDebit - allKredit

		var akhirDebit, akhirKredit float64
		if saldoAkhir > 0 {
			akhirDebit = saldoAkhir
			akhirKredit = 0
		} else {
			akhirDebit = 0
			akhirKredit = saldoAkhir
		}

		account["saldo_akhir"] = []map[string]interface{}{}
		account["saldo_akhir"] = map[string]interface{}{
			"total_debit":  akhirDebit,
			"total_kredit": akhirKredit,
		}

		delete(account, "expense_is_saldo_awal")
		delete(account, "expenses")
		delete(account, "expense_debit")
		delete(account, "expense_kredit")
		delete(account, "created_at")
		delete(account, "updated_at")
		delete(account, "company_id")
		delete(account, "is_native")
		delete(account, "account_category_id")
	}

	utils.PrettyPrint(accountMap)

	for _, account := range accountMap {
		accountCode, _ := account["account_code"].(string)
		firstTwo := ""
		if len(accountCode) >= 2 {
			firstTwo = accountCode[:2]
		}
		switch firstTwo {
		case "11":
			//masukan account
			TrialBalanceData["aset_lancar"].(map[string]interface{})["accounts"] = append(
				TrialBalanceData["aset_lancar"].(map[string]interface{})["accounts"].([]map[string]interface{}), account)

			//sum total saldo awal debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_debit"].(float64) + account["saldo_awal"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo awal kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_awal"].(map[string]interface{})["total_kredit"].(float64)

			//sum total saldo pergerakan debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_debit"].(float64) + account["saldo_pergerakan"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo pergerakan kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_pergerakan"].(map[string]interface{})["total_kredit"].(float64)

			//sum total saldo akhir debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_debit"].(float64) + account["saldo_akhir"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo akhir kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_akhir"].(map[string]interface{})["total_kredit"].(float64)
		case "12":
			//masukan account
			TrialBalanceData["aset_tetap"].(map[string]interface{})["accounts"] = append(
				TrialBalanceData["aset_tetap"].(map[string]interface{})["accounts"].([]map[string]interface{}), account)

			//sum total saldo awal debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_debit"].(float64) + account["saldo_awal"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo awal kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_awal"].(map[string]interface{})["total_kredit"].(float64)

			//sum total saldo pergerakan debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_debit"].(float64) + account["saldo_pergerakan"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo pergerakan kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_pergerakan"].(map[string]interface{})["total_kredit"].(float64)

			//sum total saldo akhir debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_debit"].(float64) + account["saldo_akhir"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo akhir kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_akhir"].(map[string]interface{})["total_kredit"].(float64)
		case "13":
			//masukan account
			TrialBalanceData["aset_lainnya"].(map[string]interface{})["accounts"] = append(
				TrialBalanceData["aset_lainnya"].(map[string]interface{})["accounts"].([]map[string]interface{}), account)

			//sum total saldo awal debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_debit"].(float64) + account["saldo_awal"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo awal kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_awal"].(map[string]interface{})["total_kredit"].(float64)

			//sum total saldo pergerakan debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_debit"].(float64) + account["saldo_pergerakan"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo pergerakan kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_pergerakan"].(map[string]interface{})["total_kredit"].(float64)

			//sum total saldo akhir debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_debit"].(float64) + account["saldo_akhir"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo akhir kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_akhir"].(map[string]interface{})["total_kredit"].(float64)
		case "21":
			//masukan account
			TrialBalanceData["kj_pendek"].(map[string]interface{})["accounts"] = append(
				TrialBalanceData["kj_pendek"].(map[string]interface{})["accounts"].([]map[string]interface{}), account)

			//sum total saldo awal debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_debit"].(float64) + account["saldo_awal"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo awal kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_awal"].(map[string]interface{})["total_kredit"].(float64)

			//sum total saldo pergerakan debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_debit"].(float64) + account["saldo_pergerakan"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo pergerakan kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_pergerakan"].(map[string]interface{})["total_kredit"].(float64)

			//sum total saldo akhir debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_debit"].(float64) + account["saldo_akhir"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo akhir kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_akhir"].(map[string]interface{})["total_kredit"].(float64)
		case "22":
			//masukan account
			TrialBalanceData["kj_panjang"].(map[string]interface{})["accounts"] = append(
				TrialBalanceData["kj_panjang"].(map[string]interface{})["accounts"].([]map[string]interface{}), account)

			//sum total saldo awal debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_debit"].(float64) + account["saldo_awal"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo awal kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_awal"].(map[string]interface{})["total_kredit"].(float64)

			//sum total saldo pergerakan debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_debit"].(float64) + account["saldo_pergerakan"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo pergerakan kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_pergerakan"].(map[string]interface{})["total_kredit"].(float64)

			//sum total saldo akhir debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_debit"].(float64) + account["saldo_akhir"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo akhir kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_akhir"].(map[string]interface{})["total_kredit"].(float64)
		case "31":
			//masukan account
			TrialBalanceData["ekuitas"].(map[string]interface{})["accounts"] = append(
				TrialBalanceData["ekuitas"].(map[string]interface{})["accounts"].([]map[string]interface{}), account)

			//sum total saldo awal debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_debit"].(float64) + account["saldo_awal"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo awal kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_awal"].(map[string]interface{})["total_kredit"].(float64)

			//sum total saldo pergerakan debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_debit"].(float64) + account["saldo_pergerakan"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo pergerakan kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_pergerakan"].(map[string]interface{})["total_kredit"].(float64)

			//sum total saldo akhir debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_debit"].(float64) + account["saldo_akhir"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo akhir kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_akhir"].(map[string]interface{})["total_kredit"].(float64)
		case "41":
			//masukan account
			TrialBalanceData["pendapatan"].(map[string]interface{})["accounts"] = append(
				TrialBalanceData["pendapatan"].(map[string]interface{})["accounts"].([]map[string]interface{}), account)

			//sum total saldo awal debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_debit"].(float64) + account["saldo_awal"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo awal kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_awal"].(map[string]interface{})["total_kredit"].(float64)

			//sum total saldo pergerakan debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_debit"].(float64) + account["saldo_pergerakan"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo pergerakan kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_pergerakan"].(map[string]interface{})["total_kredit"].(float64)

			//sum total saldo akhir debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_debit"].(float64) + account["saldo_akhir"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo akhir kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_akhir"].(map[string]interface{})["total_kredit"].(float64)
		case "42":
			//masukan account
			TrialBalanceData["pendapatan_lainnya"].(map[string]interface{})["accounts"] = append(
				TrialBalanceData["pendapatan_lainnya"].(map[string]interface{})["accounts"].([]map[string]interface{}), account)

			//sum total saldo awal debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_debit"].(float64) + account["saldo_awal"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo awal kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_awal"].(map[string]interface{})["total_kredit"].(float64)

			//sum total saldo pergerakan debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_debit"].(float64) + account["saldo_pergerakan"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo pergerakan kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_pergerakan"].(map[string]interface{})["total_kredit"].(float64)

			//sum total saldo akhir debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_debit"].(float64) + account["saldo_akhir"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo akhir kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_akhir"].(map[string]interface{})["total_kredit"].(float64)
		case "51", "52":
			//masukan account
			TrialBalanceData["beban"].(map[string]interface{})["accounts"] = append(
				TrialBalanceData["beban"].(map[string]interface{})["accounts"].([]map[string]interface{}), account)

			//sum total saldo awal debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_debit"].(float64) + account["saldo_awal"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo awal kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_awal"].(map[string]interface{})["total_kredit"].(float64)

			//sum total saldo pergerakan debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_debit"].(float64) + account["saldo_pergerakan"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo pergerakan kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_pergerakan"].(map[string]interface{})["total_kredit"].(float64)

			//sum total saldo akhir debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_debit"].(float64) + account["saldo_akhir"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo akhir kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_akhir"].(map[string]interface{})["total_kredit"].(float64)
		case "53":
			//masukan account
			TrialBalanceData["beban_lainnya"].(map[string]interface{})["accounts"] = append(
				TrialBalanceData["beban_lainnya"].(map[string]interface{})["accounts"].([]map[string]interface{}), account)

			//sum total saldo awal debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_debit"].(float64) + account["saldo_awal"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo awal kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_awal"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_awal"].(map[string]interface{})["total_kredit"].(float64)

			//sum total saldo pergerakan debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_debit"].(float64) + account["saldo_pergerakan"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo pergerakan kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_pergerakan"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_pergerakan"].(map[string]interface{})["total_kredit"].(float64)

			//sum total saldo akhir debit
			TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_debit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_debit"].(float64) + account["saldo_akhir"].(map[string]interface{})["total_debit"].(float64)
			//sum total saldo akhir kredit
			TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_kredit"] = TrialBalanceData["total"].(map[string]interface{})["saldo_akhir"].(map[string]interface{})["total_kredit"].(float64) + account["saldo_akhir"].(map[string]interface{})["total_kredit"].(float64)
		}
	}

	return utils.Success(c, fiber.StatusOK, "OK", TrialBalanceData, nil)

}

func reportQuery(c *fiber.Ctx) (map[string]map[string]interface{}, error) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	cid, err := utils.GetUserData(c, "cid")
	if err != nil {
		return nil, err
	}

	layout := "2006-01-02 15:04:05"
	var sd, ed *time.Time

	if startDate != "" {
		t, err := time.Parse(layout, startDate+" 00:00:00")
		if err != nil {
			return nil, err
		}
		sd = &t
	}
	if endDate != "" {
		t, err := time.Parse(layout, endDate+" 23:59:59")
		if err != nil {
			return nil, err
		}
		ed = &t
	}

	query := database.DB.Table("accounts").
		Select(`
            accounts.*,
			records.created_at AS records_created_at,
            expenses.debit AS expense_debit,
            expenses.kredit AS expense_kredit,
            expenses.is_saldo_awal AS expense_is_saldo_awal
        `).
		Joins("LEFT JOIN expenses ON expenses.account_id = accounts.id").
		Joins("LEFT JOIN records ON records.id = expenses.record_id").
		Joins("LEFT JOIN users ON users.id = records.user_id AND expenses.id IS NOT NULL").
		Where("(accounts.company_id = ? OR accounts.company_id IS NULL) AND (expenses.id IS NULL OR users.company_id = ?)", cid, cid).
		Group("accounts.id, expenses.id, records.id")

	// Fetch accounts with joined expenses
	rows, err := query.Rows()
	if err != nil {
		return nil, err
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
			return nil, err
		}

		for i, colName := range columns {
			row[colName] = *(columnPointers[i].(*interface{}))
		}

		accountID := row["id"].(string)
		if _, exists := accountMap[accountID]; !exists {
			accountMap[accountID] = row
			accountMap[accountID]["expenses"] = []map[string]interface{}{}
		}

		accountMap[accountID]["expenses"] = append(
			accountMap[accountID]["expenses"].([]map[string]interface{}),
			map[string]interface{}{
				"debit":          row["expense_debit"],
				"kredit":         row["expense_kredit"],
				"is_saldo_awal":  row["expense_is_saldo_awal"],
				"saldo_berjalan": 0.0,
			},
		)
	}

	for _, account := range accountMap {
		recCreated, ok := account["records_created_at"].(time.Time)
		var runningBalance float64
		expenses := account["expenses"].([]map[string]interface{})

		for _, expense := range expenses {
			if ok || !recCreated.IsZero() {
				if (sd == nil || !recCreated.Before(*sd)) && (ed == nil || !recCreated.After(*ed)) {
					if expense["debit"] != nil {
						amount := expense["debit"].(float64)
						runningBalance += amount
					}
					if expense["kredit"] != nil {
						amount := expense["kredit"].(float64)
						runningBalance -= amount
					}
				} else {
					runningBalance += 0
				}
			} else {
				runningBalance += 0
			}
			expense["saldo_berjalan"] = runningBalance
		}

		account["running_balance_total"] = runningBalance

		delete(account, "expense_is_saldo_awal")
		delete(account, "expenses")
		delete(account, "expense_debit")
		delete(account, "expense_kredit")
		delete(account, "created_at")
		delete(account, "updated_at")
		delete(account, "company_id")
		delete(account, "is_native")
		delete(account, "account_category_id")
	}

	return accountMap, nil
}
