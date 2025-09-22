package controllers

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gatorsigmacoder/fiber-akuntansi/src/app/http/models"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/database"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/dtos"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/utils"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/websocketRegistry"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm/clause"
)

type CreateReimburseRequest struct {
	UserId          string `json:"user_id" form:"user_id" validate:"required"`
	Subject         string `json:"subject" form:"subject" validate:"required"`
	TransactionDate string `json:"transaction_date" form:"transaction_date" validate:"required"`
	Amount          string `json:"amount" form:"amount" validate:"required"`
}

type DefineProcessStatus struct {
	Status string `json:"status" form:"status" validate:"required"`
}

type ProcessReimburseRequest struct {
	UserId            uuid.UUID `json:"user_id" form:"user_id" validate:"required,uuid"`
	Reference         string    `json:"reference" form:"reference" validate:"gte=2,lte=128"`
	TransactionNumber string    `json:"transaction_number" form:"transaction_number" validate:"gte=2,lte=128"`
	Type              string    `json:"type" form:"type" validate:"required,oneof=income expense"`
	TagId             uuid.UUID `json:"tag_id" form:"tag_id" validate:"required,uuid"`
	// Attachment string    `json:"attachment" form:"attachment"`
	// Expenses        []dtos.ExpenseRequest `json:"expenses" form:"expenses" validate:"required"`
	TransactionDate *time.Time `json:"transaction_date" form:"transaction_date" validate:"required"`
}

func GetReimburse(c *fiber.Ctx) error {
	var reimburses []*models.Reimburse
	var totalDatas int64
	page := c.QueryInt("page", 1)
	per_page := c.QueryInt("per_page", 10)
	offset := (page - 1) * per_page

	database.DB.Model(&models.Reimburse{}).Count(&totalDatas)

	user := c.Query("user_id")
	query := database.DB.Model(&models.Reimburse{})
	if user != "" {
		query = query.Where("user_id = ?", user) // ILIKE for case-insensitive search
	}

	if err := query.Offset(offset).Limit(per_page).Find(&reimburses).Error; err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Something wrong", nil, nil)
	}

	data := utils.PaginationResponse(reimburses, totalDatas, page, per_page)
	return utils.Success(c, fiber.StatusOK, "OK", data, nil)
}

func GetReimburseApproval(c *fiber.Ctx) error {
	var reimburses []map[string]interface{}
	var totalDatas int64
	page := c.QueryInt("page", 1)
	per_page := c.QueryInt("per_page", 10)
	offset := (page - 1) * per_page
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	name := c.Query("name")
	status := c.Query("status")
	company_id := c.Query("company_id")
	if company_id == "" {
		return utils.Error(c, fiber.StatusBadRequest, "Company ID is required", nil, nil)
	}

	query := `
        SELECT 
            reimburses.*,
            users.id AS user_id,
			users.name AS user_name
        FROM reimburses
        LEFT JOIN users ON reimburses.user_id = users.id
        WHERE users.company_id = ?`

	args := []interface{}{}
	args = append(args, company_id)
	if name != "" {
		query += " AND users.name ILIKE ?"
		args = append(args, "%"+name+"%")
	}

	if status != "" {
		query += " AND reimburses.status = ?"
		args = append(args, status)
	}

	if startDate != "" && endDate != "" {
		startDate += " 00:00:00"
		endDate += " 23:59:59"
		query += " AND reimburses.created_at BETWEEN ? AND ?"
		args = append(args, startDate, endDate)
	} else if startDate != "" {
		startDate += " 00:00:00"
		query += " AND reimburses.created_at >= ?"
		args = append(args, startDate)
	} else if endDate != "" {
		endDate += " 23:59:59"
		query += " AND reimburses.created_at <= ?"
		args = append(args, endDate)
	}

	query += `
		GROUP BY reimburses.id, users.id
		ORDER BY reimburses.id
		LIMIT ? OFFSET ?
	`
	args = append(args, per_page, offset)

	// Execute the query
	rows, err := database.DB.Raw(query, args...).Rows()
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Failed to fetch records: "+err.Error(), nil, nil)
	}
	defer rows.Close()
	// Dynamically map the rows to a slice of maps
	reimbursesMap := make(map[string]map[string]interface{})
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
		reimburseID := row["id"].(string)
		if _, exists := reimbursesMap[reimburseID]; !exists {
			reimbursesMap[reimburseID] = row
		}
	}

	for _, reimburse := range reimbursesMap {
		reimburses = append(reimburses, reimburse)
	}
	// Count total records
	if err := database.DB.
		Raw(`
        SELECT COUNT(*) 
        FROM reimburses
        JOIN users ON reimburses.user_id = users.id
        WHERE users.company_id = ?
    `, company_id).
		Scan(&totalDatas).Error; err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, "Failed counting reimburse records", err.Error(), nil)
	}

	// Prepare paginated response
	data := utils.PaginationResponse(reimburses, totalDatas, page, per_page)

	return utils.Success(c, fiber.StatusOK, "Ok", data, nil)
}

func GetReimburseById(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return utils.Error(c, fiber.StatusBadRequest, "ID is required", nil, nil)
	}

	var result struct {
		models.Reimburse
		UserName  string `json:"user_name"`
		UserEmail string `json:"user_email"`
	}

	err := database.DB.Model(&models.Reimburse{}).
		Select("reimburses.*, users.name as user_name, users.email as user_email").
		Joins("left join users on users.id = reimburses.user_id").
		Where("reimburses.id = ?", id).
		Scan(&result).Error

	if err != nil {
		return utils.Error(c, fiber.StatusNotFound, "Reimburse not found", nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "Ok", result, nil)
}

func InputReimburse(c *fiber.Ctx) error {
	var createReimburseRequest CreateReimburseRequest

	if err := c.BodyParser(&createReimburseRequest); err != nil {
		return utils.Error(c, fiber.StatusServiceUnavailable, "Service unavailable", err.Error(), nil)
	}

	sub, err := utils.GetUserData(c, "sub")
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	myName, err := utils.GetUserData(c, "name")
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	cid, err := utils.GetUserData(c, "cid")
	if err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	var userFinance models.User
	if err = database.DB.Debug().Model(&models.User{}).
		Joins("JOIN roles ON roles.id = users.role_id").
		Where("roles.name = ? AND users.company_id = ?", "Finance", cid).
		First(&userFinance).Error; err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	var fileName string
	file, err := c.FormFile("attachment")
	if err == nil && file != nil {
		// Validasi ekstensi file
		fileExt := filepath.Ext(file.Filename)
		if fileExt != ".jpg" && fileExt != ".png" && fileExt != ".pdf" {
			return utils.Error(c, fiber.StatusBadRequest, "Only .jpg/.png/.pdf files are allowed", nil, nil)
		}

		// Tentukan lokasi penyimpanan file
		storagePath := "./storage/uploads/reimburse/"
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
			tx.Rollback() // Rollback the transaction in case of a panic
		}
	}()

	createData := map[string]interface{}{
		"user_id":          createReimburseRequest.UserId,
		"subject":          createReimburseRequest.Subject,
		"transaction_date": createReimburseRequest.TransactionDate,
		"attachment":       fileName,
		"amount":           createReimburseRequest.Amount,
		"created_at":       time.Now(),
	}

	createProc := tx.Table("reimburses").
		Clauses(clause.Returning{}).
		Create(createData)
	if createProc.Error != nil {
		tx.Rollback()
		return utils.Error(c, fiber.StatusInternalServerError, "Failed creating reimburse", nil, nil)
	}

	newMessage := "Ada pengajuan reimburse dari " + myName
	notification := map[string]interface{}{
		"sender_id":    sub,
		"recipient_id": userFinance.ID,
		"type":         "reimburse",
		"entity_id":    createData["id"],
		"payload": map[string]interface{}{
			"message": newMessage,
		},
		"is_read":    false,
		"created_at": time.Now(),
	}

	newNotification := tx.Debug().Model(&models.Notification{}).Create(notification)
	if newNotification.Error != nil {
		tx.Rollback()
		return utils.Error(c, fiber.StatusInternalServerError, newNotification.Error.Error(), nil, nil)
	}

	if err := tx.Commit().Error; err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	websocketRegistry.Registry.BroadcastToUser(userFinance.ID.String(), []byte(newMessage))

	return utils.Success(c, fiber.StatusCreated, "Success Created new Reimburse", nil, nil)
}

func ProcessReimburse(c *fiber.Ctx) error {
	var defineProcessStatus DefineProcessStatus
	// if err := c.BodyParser(&defineProcessStatus); err != nil {
	// 	return utils.Error(c, fiber.StatusServiceUnavailable, "Service unavailable", err.Error())
	// }

	if err := c.BodyParser(&defineProcessStatus); err != nil {
		return utils.Error(c, fiber.StatusBadRequest, err.Error(), nil, nil)
	}

	if defineProcessStatus.Status == "approved" {
		var processReimburseRequest ProcessReimburseRequest

		// return utils.Success(c, fiber.StatusOK, "Ok", processReimburseRequest)

		if err := c.BodyParser(&processReimburseRequest); err != nil {
			return utils.Error(c, fiber.StatusBadRequest, "Service unavailable", err.Error(), nil)
		}

		if err := utils.ValidateRequest(c, processReimburseRequest); err != nil {
			return utils.Error(c, fiber.StatusBadRequest, err.Error(), nil, nil)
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

		newRecord := models.Record{
			UserId:            processReimburseRequest.UserId,
			Reference:         processReimburseRequest.Reference,
			TransactionNumber: processReimburseRequest.TransactionNumber,
			Type:              processReimburseRequest.Type,
			TagId:             processReimburseRequest.TagId,
			Attachment:        fileName,
			TransactionDate:   processReimburseRequest.TransactionDate,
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

		id := c.Params("id")
		updateData := map[string]interface{}{
			"status": defineProcessStatus.Status,
		}

		createProc := tx.Debug().Model(&models.Reimburse{}).Where("id = ?", id).Updates(updateData)
		if createProc.Error != nil {
			tx.Rollback()
			return utils.Error(c, fiber.StatusInternalServerError, "Failed updating reimburse", nil, nil)
		}

		approveData := map[string]interface{}{
			"record_id":    newRecord.ID,
			"reimburse_id": id,
		}
		approve := tx.Debug().Model(&models.ApprovedReimburse{}).Create(approveData)
		if approve.Error != nil {
			tx.Rollback()
			return utils.Error(c, fiber.StatusInternalServerError, "Failed approval reimburse", nil, nil)
		}

		myName, err := utils.GetUserData(c, "name")
		if err != nil {
			return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
		}
		sub, err := utils.GetUserData(c, "sub")
		if err != nil {
			return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
		}
		newMessage := "Pengajuan reimburse-mu sudah disetujui oleh " + myName
		notification := map[string]interface{}{
			"sender_id":    sub,
			"recipient_id": processReimburseRequest.UserId,
			"type":         "reimburse",
			"entity_id":    id,
			"payload": map[string]interface{}{
				"message": newMessage,
			},
			"is_read":    false,
			"created_at": time.Now(),
		}

		newNotification := tx.Debug().Model(&models.Notification{}).Create(notification)
		if newNotification.Error != nil {
			tx.Rollback()
			return utils.Error(c, fiber.StatusInternalServerError, newNotification.Error.Error(), nil, nil)
		}

		if err := tx.Commit().Error; err != nil {
			tx.Rollback()
			return utils.Error(c, fiber.StatusInternalServerError, "Failed to commit transaction: "+err.Error(), nil, nil)
		}

		websocketRegistry.Registry.BroadcastToUser(processReimburseRequest.UserId.String(), []byte(newMessage))
	} else {
		var updated models.Reimburse
		id := c.Params("id")
		updateData := map[string]interface{}{
			"status": defineProcessStatus.Status,
		}

		tx := database.DB.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()

		createProc := tx.Model(&models.Reimburse{}).
			Clauses(clause.Returning{}).
			Where("id = ?", id).
			Updates(updateData).
			Scan(&updated)

		if createProc.Error != nil {
			tx.Rollback()
			return utils.Error(c, fiber.StatusInternalServerError, "Failed updating reimburse", nil, nil)
		}

		sub, err := utils.GetUserData(c, "sub")
		if err != nil {
			return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
		}
		newMessage := "Pengajuan reimburse-mu tidak disetujui"
		notification := map[string]interface{}{
			"sender_id":    sub,
			"recipient_id": updated.UserId,
			"type":         "reimburse",
			"entity_id":    id,
			"payload": map[string]interface{}{
				"message": newMessage,
			},
			"is_read":    false,
			"created_at": time.Now(),
		}

		newNotification := tx.Debug().Model(&models.Notification{}).Create(notification)
		if newNotification.Error != nil {
			tx.Rollback()
			return utils.Error(c, fiber.StatusInternalServerError, newNotification.Error.Error(), nil, nil)
		}

		if err := tx.Commit().Error; err != nil {
			tx.Rollback()
			return utils.Error(c, fiber.StatusInternalServerError, "Failed to commit transaction: "+err.Error(), nil, nil)
		}

		websocketRegistry.Registry.BroadcastToUser(updated.UserId.String(), []byte(newMessage))
	}

	return utils.Success(c, fiber.StatusCreated, "Success updated Reimburse", nil, nil)
}

func DeleteReimburse(c *fiber.Ctx) error {
	reimburse := new(models.Reimburse)

	id := c.Params("id")

	type getReimburse struct {
		ID                     string `json:"id"`
		Attachment             string `json:"attachment"`
		ApprovedReimburseCount int64  `json:"approved_reimburse_count"`
	}

	var getReimburses getReimburse

	query := database.DB.Table("reimburses").
		Select("reimburses.id, reimburses.attachment, COUNT(approved_reimburses.id) AS approved_reimburse_count").
		Joins("LEFT JOIN approved_reimburses ON approved_reimburses.reimburse_id = reimburses.id").
		Where("reimburses.id = ?", id).
		Group("reimburses.id")

	if err := query.Scan(&getReimburses).Error; err != nil {
		return utils.Error(c, fiber.StatusInternalServerError, err.Error(), nil, nil)
	}

	if getReimburses.ApprovedReimburseCount > 0 {
		return utils.Error(c, fiber.StatusForbidden, "Reimburse sudah diproses", nil, nil)
	}

	if getReimburses.Attachment != "" {
		storagePath := "./storage/uploads/records/" // adjust this path as needed
		filePath := filepath.Join(storagePath, getReimburses.Attachment)
		if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
			return utils.Error(c, fiber.StatusInternalServerError, "Failed to delete attachment file", err.Error(), nil)
		}
	}

	result := database.DB.Debug().Where("id = ?", id).Delete(&reimburse)

	if result.RowsAffected == 0 {
		return utils.Error(c, fiber.StatusNotFound, "Reimburse not found", nil, nil)
	}

	return utils.Success(c, fiber.StatusOK, "Delete reimburse successfully", nil, nil)
}
