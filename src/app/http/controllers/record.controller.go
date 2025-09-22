package controllers

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/gatorsigmacoder/fiber-akuntansi/src/app/http/models"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/database"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/dtos"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func InputRecord(c *fiber.Ctx) error {
	record := new(dtos.InputRecordRequest)

	if err := c.BodyParser(record); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Invalid request payload: "+err.Error(), nil, nil)
	}

	expensesJSON := c.FormValue("expenses")
	if expensesJSON == "" {
		return utils.Error(c, fiber.StatusBadRequest, "Expenses cannot be empty", nil, nil)
	}

	var expenses []dtos.ExpenseRequest
	if err := json.Unmarshal([]byte(expensesJSON), &expenses); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Invalid expenses format: "+err.Error(), nil, nil)
	}

	if len(expenses) == 0 {
		return utils.Error(c, fiber.StatusBadRequest, "Expenses cannot be empty", nil, nil)
	}

	var fileName string

	// Tangani unggahan file
	file, err := c.FormFile("attachment")
	if err == nil && file != nil {
		// Validasi ekstensi file
		fileExt := filepath.Ext(file.Filename)
		if fileExt != ".jpg" && fileExt != ".png" && fileExt != ".pdf" {
			return utils.Error(c, fiber.StatusBadRequest, "Only .jpg files are allowed", nil, nil)
		}

		// Tentukan lokasi penyimpanan file
		storagePath := "./storage/uploads/records/"
		if err := os.MkdirAll(storagePath, os.ModePerm); err != nil {
			return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
		}

		// Buat nama file unik untuk menghindari konflik
		fileName = fmt.Sprintf("%s-%s", uuid.New().String(), file.Filename)
		filePath := filepath.Join(storagePath, fileName)

		// Simpan file ke storage aplikasi
		if err := c.SaveFile(file, filePath); err != nil {
			return utils.Error(c, fiber.StatusInternalServerError, "Failed to save file", nil, nil)
		}
	}

	for _, ex := range expenses {
		if ex.IsSaldoAwal == "1" {
			type RecordExpense struct {
				RecordID  string `gorm:"column:id"`
				ExpenseID string `gorm:"column:expenses_id"`
				// add more fields as needed
			}

			var results []RecordExpense

			err := database.DB.Table("records").
				Select("records.id as id, expenses.id as expenses_id").
				Joins("LEFT JOIN expenses ON expenses.record_id = records.id").
				Where("records.user_id = ?", record.UserId).
				Where("expenses.account_id = ?", ex.AccountId).
				Where("expenses.is_saldo_awal = ?", "1").
				Scan(&results).
				Error

			if err != nil {
				log.Printf("Query failed: %v", err)
			}

			if len(results) == 0 {
				log.Printf("No matching record found")
			} else {
				log.Printf("Matching record found")
				recExp := results[0]

				// Delete record
				delRec := database.DB.
					Where("id = ?", recExp.RecordID).
					Delete(&models.Record{})

				if delRec.Error != nil || delRec.RowsAffected == 0 {
					log.Printf("Delete record failed: %v", delRec.Error)
				}

				// Delete expense
				delEx := database.DB.
					Where("id = ?", recExp.ExpenseID).
					Delete(&models.Expense{})

				if delEx.Error != nil || delEx.RowsAffected == 0 {
					log.Printf("Delete expense failed: %v", delEx.Error)
				}
			}
		}
	}

	tx := database.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	newRecord := models.Record{
		UserId:            record.UserId,
		Reference:         record.Reference,
		TransactionNumber: record.TransactionNumber,
		Type:              record.Type,
		TagId:             record.TagId,
		Attachment:        fileName,
		TransactionDate:   record.TransactionDate,
	}

	if err = tx.Debug().Create(&newRecord).Error; err != nil {
		tx.Rollback()
		return utils.Error(c, fiber.StatusBadRequest, err.Error(), nil, nil)
	}

	for _, expense := range expenses {
		newExpense := models.Expense{
			RecordId:    newRecord.ID,
			AccountId:   expense.AccountId,
			Description: expense.Description,
			Debit:       expense.Debit,
			Kredit:      expense.Kredit,
			IsSaldoAwal: func() string {
				if expense.IsSaldoAwal != "" {
					return expense.IsSaldoAwal
				}
				return "0"
			}(),
		}

		if err := tx.Debug().Create(&newExpense).Error; err != nil {
			tx.Rollback()
			return utils.Error(c, fiber.StatusInternalServerError, "Failed creating expense : "+err.Error(), nil, nil)
		}
	}

	if err := tx.Commit().Error; err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Failed to commit transaction: "+err.Error(), nil, nil)
	}

	return utils.Success(c, fiber.StatusCreated, "Created", nil, nil)
}

func GetRecord(c *fiber.Ctx) error {
	var records []map[string]interface{}
	var totalDatas int64

	page := c.QueryInt("page", 1)
	perPage := c.QueryInt("per_page", 10)
	offset := (page - 1) * perPage
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	nameFilter := c.Query("name")
	recordType := c.Query("type")

	cid, err := utils.GetUserData(c, "cid")
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	// Build the base query
	query := `
        SELECT 
            records.*,
            expenses.id AS expense_id,
            expenses.account_id AS expense_account_id,
            expenses.description AS expense_description,
            expenses.debit AS expense_debit,
			expenses.kredit AS expense_kredit,
            accounts.name AS expense_account_name,
			accounts.account_code AS expense_account_code,
			tags.name AS tag_name
        FROM records
        LEFT JOIN expenses ON expenses.record_id = records.id
		LEFT JOIN users ON users.id = records.user_id
        LEFT JOIN accounts ON accounts.id = expenses.account_id
		LEFT JOIN tags ON tags.id = records.tag_id
        WHERE records.type != 'Saldo Awal'
		AND users.company_id = ?
    `

	// Prepare query arguments
	args := []interface{}{}
	args = append(args, cid)
	if nameFilter != "" {
		query += " AND records.reference ILIKE ?"
		args = append(args, "%"+nameFilter+"%")
	}

	if recordType != "" {
		query += " AND records.type = ?"
		args = append(args, recordType)
	}

	if startDate != "" && endDate != "" {
		startDate += " 00:00:00"
		endDate += " 23:59:59"
		query += " AND records.created_at BETWEEN ? AND ?"
		args = append(args, startDate, endDate)
	} else if startDate != "" {
		startDate += " 00:00:00"
		query += " AND records.created_at >= ?"
		args = append(args, startDate)
	} else if endDate != "" {
		endDate += " 23:59:59"
		query += " AND records.created_at <= ?"
		args = append(args, endDate)
	}

	// Add grouping and ordering
	query += `
		GROUP BY records.id, expenses.id, accounts.name, tags.name, accounts.account_code
		ORDER BY records.id
		LIMIT ? OFFSET ?
	`
	args = append(args, perPage, offset)

	// Execute the query
	rows, err := database.DB.Raw(query, args...).Rows()
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Failed to fetch records: "+err.Error(), nil, nil)
	}
	defer rows.Close()
	// Dynamically map the rows to a slice of maps
	recordMap := make(map[string]map[string]interface{})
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

		// Group expenses under their respective records
		recordID := row["id"].(string)
		if _, exists := recordMap[recordID]; !exists {
			recordMap[recordID] = row
			recordMap[recordID]["expenses"] = []map[string]interface{}{}
		}

		// Add expense details to the "expenses" array
		expense := map[string]interface{}{
			"id":           row["expense_id"],
			"account_id":   row["expense_account_id"],
			"description":  row["expense_description"],
			"debit":        row["expense_debit"],
			"kredit":       row["expense_kredit"],
			"account_name": row["expense_account_name"],
			"account_code": row["expense_account_code"],
		}
		recordMap[recordID]["expenses"] = append(recordMap[recordID]["expenses"].([]map[string]interface{}), expense)

		total_kredit := 0.0
		total_debit := 0.0
		for _, expense := range recordMap[recordID]["expenses"].([]map[string]interface{}) {
			if expense["debit"] != 0 {
				total_debit += expense["debit"].(float64)
			}

			if expense["kredit"] != 0 {
				total_kredit += expense["kredit"].(float64)
			}
		}
		// Add total_kredit and total_debit to the record
		recordMap[recordID]["total_kredit"] = total_kredit
		recordMap[recordID]["total_debit"] = total_debit
	}

	// Convert the map to a slice of records
	for _, record := range recordMap {
		// Remove unnecessary fields
		delete(record, "expense_account_id")
		delete(record, "expense_account_name")
		delete(record, "expense_amount")
		delete(record, "expense_description")
		delete(record, "expense_id")
		delete(record, "expense_identifier")

		records = append(records, record)
	}

	// Count total records
	database.DB.Raw("SELECT COUNT(*) FROM records").Scan(&totalDatas)

	// Prepare paginated response
	data := utils.PaginationResponse(records, totalDatas, page, perPage)

	return utils.Success(c, fiber.StatusOK, "Ok", data, nil)
}

func GetRecordById(c *fiber.Ctx) error {
	id := c.Params("id")

	var existingRecord models.Record
	if err := database.DB.Preload("Expenses").Where("id = ?", id).First(&existingRecord).Error; err != nil {
		return utils.Error(c, fiber.StatusNotFound, "Record tidak ditemukan", nil, nil)
	}
	return utils.Success(c, fiber.StatusOK, "Ok", existingRecord, nil)
}

func UpdateRecord(c *fiber.Ctx) error {
	id := c.Params("id")
	var existingRecord models.Record
	if err := database.DB.Where("id = ?", id).First(&existingRecord).Error; err != nil {
		return utils.Error(c, fiber.StatusNotFound, "Record tidak ditemukan", nil, nil)
	}

	record := new(dtos.UpdateRecordRequest)

	if err := c.BodyParser(record); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Invalid request payload: "+err.Error(), nil, nil)
	}

	expensesJSON := c.FormValue("expenses")
	if expensesJSON == "" {
		return utils.Error(c, fiber.StatusBadRequest, "Expenses cannot be empty", nil, nil)
	}

	var expenses []dtos.UpdateExpenseRequest
	if err := json.Unmarshal([]byte(expensesJSON), &expenses); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, "Invalid expenses format: "+err.Error(), nil, nil)
	}

	if len(expenses) == 0 {
		return utils.Error(c, fiber.StatusBadRequest, "Expenses cannot be empty", nil, nil)
	}

	var fileName string
	fileName = existingRecord.Attachment

	// Tangani unggahan file
	file, err := c.FormFile("attachment")
	if err == nil && file != nil {
		//kalo ada file di db, hapus dulu
		if existingRecord.Attachment != "" {
			path := filepath.Join("storage", "uploads", "records", existingRecord.Attachment)
			err := os.Remove(path)
			if err != nil {
				if os.IsNotExist(err) {
					fmt.Println("File already gone:", path)
				} else if os.IsPermission(err) {
					fmt.Println("Permission denied:", path)
				} else {
					fmt.Println("Failed to delete:", err)
				}
			} else {
				fmt.Println("Deleted successfully:", path)
			}
		}
		// Validasi ekstensi file
		fileExt := filepath.Ext(file.Filename)
		if fileExt != ".jpg" && fileExt != ".png" && fileExt != ".pdf" {
			return utils.Error(c, fiber.StatusBadRequest, "Only .jpg files are allowed", nil, nil)
		}

		// Tentukan lokasi penyimpanan file
		storagePath := "./storage/uploads/records/"
		if err := os.MkdirAll(storagePath, os.ModePerm); err != nil {
			return utils.Error(c, fiber.StatusInternalServerError, "Failed to create storage directory", nil, nil)
		}

		// Buat nama file unik untuk menghindari konflik
		fileName = fmt.Sprintf("%s-%s", uuid.New().String(), file.Filename)
		filePath := filepath.Join(storagePath, fileName)

		// Simpan file ke storage aplikasi
		if err := c.SaveFile(file, filePath); err != nil {
			return utils.Error(c, fiber.StatusInternalServerError, "Failed to save file", nil, nil)
		}
	}

	tx := database.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	updateRecord := map[string]interface{}{
		"user_id":            record.UserId,
		"reference":          record.Reference,
		"transaction_number": record.TransactionNumber,
		"type":               record.Type,
		"tag_id":             record.TagId,
		"attachment":         fileName,
		"transaction_date":   record.TransactionDate,
	}

	if err = tx.Model(&models.Record{}).Where("id = ?", id).Updates(updateRecord).Error; err != nil {
		tx.Rollback()
		return utils.Error(c, fiber.StatusBadRequest, err.Error(), nil, nil)
	}

	for _, expense := range expenses {
		updateExpense := map[string]interface{}{
			"account_id":  expense.AccountId,
			"description": expense.Description,
			"debit":       expense.Debit,
			"kredit":      expense.Kredit,
			"is_saldo_awal": func() string {
				if expense.IsSaldoAwal != "" {
					return expense.IsSaldoAwal
				}
				return "0"
			}(),
		}

		if err := tx.Model(&models.Expense{}).Where("id = ?", expense.Id).Updates(updateExpense).Error; err != nil {
			tx.Rollback()
			return utils.Error(c, fiber.StatusInternalServerError, "Failed updating expense : "+err.Error(), nil, nil)
		}
	}

	newUpdateTrack := models.RecordUpdateHistory{
		UserId:   existingRecord.UserId,
		RecordId: existingRecord.ID,
	}

	if err = tx.Create(&newUpdateTrack).Error; err != nil {
		tx.Rollback()
		return utils.Error(c, fiber.StatusBadRequest, err.Error(), nil, nil)
	}

	if err := tx.Commit().Error; err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Failed to commit transaction: "+err.Error(), nil, nil)
	}

	return utils.Success(c, fiber.StatusCreated, "Created", nil, nil)
}

func DeleteRecord(c *fiber.Ctx) error {
	record := new(models.Record)

	id := c.Params("id")

	var existingRecord models.Record
	if err := database.DB.Debug().Where("id = ?", id).First(&existingRecord).Error; err != nil {
		return utils.Error(c, fiber.StatusNotFound, "Record tidak ditemukan", nil, nil)
	}

	storagePath := "./storage/uploads/records/"

	if existingRecord.Attachment != "" {
		oldFilePath := filepath.Join(storagePath, existingRecord.Attachment)
		if err := os.Remove(oldFilePath); err != nil {
			return utils.Error(c, fiber.StatusInternalServerError, "Gagal menghapus file lampiran lama", nil, nil)
		}
	}

	tx := database.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	result := tx.
		Where("record_id = ?", existingRecord.ID).
		Delete(&models.Expense{})

	if result.Error != nil {
		tx.Rollback()
		return utils.Error(c, fiber.StatusInternalServerError, result.Error.Error(), nil, nil)
	}

	result = tx.
		Where("record_id = ?", existingRecord.ID).
		Delete(&models.RecordUpdateHistory{})

	if result.Error != nil {
		tx.Rollback()
		return utils.Error(c, fiber.StatusInternalServerError, result.Error.Error(), nil, nil)
	}

	result = tx.Where("id = ?", id).Delete(&record)
	if result.Error != nil {
		tx.Rollback()
		return utils.Error(c, fiber.StatusInternalServerError, result.Error.Error(), nil, nil)
	}

	if err := tx.Commit().Error; err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Failed to commit transaction: "+err.Error(), nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "Record deleted", nil, nil)
}
