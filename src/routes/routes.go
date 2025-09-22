package routes

import (
	"github.com/gatorsigmacoder/fiber-akuntansi/src/app/http/controllers"
	jwtmiddleware "github.com/gatorsigmacoder/fiber-akuntansi/src/middleware"
	"github.com/gofiber/fiber/v2"
)

type ForgotEmailRequest struct {
	Email string `json:"email" form:"email" validate:"required"`
}

func RouteInit(r fiber.Router) {
	//auth
	// r.Get("/", func(c *fiber.Ctx) error {
	// 	return c.SendString("Hello, World!")
	// })

	r.Post("/test-notif", controllers.TestNotification)
	r.Post("/send-forgot-password", controllers.SendForgotPasswordEmail)
	r.Post("/reset-password", controllers.ResetPassword)
	r.Post("/register", controllers.RegisterUser)
	r.Get("/quote-of-dday", controllers.GetQuoteOfTheDay)

	r.Get("/set-session", controllers.SetSession)

	r.Post("/login", controllers.Login)
	//butuh token
	r.Use(jwtmiddleware.JwtMiddleware())

	//Logout
	r.Post("/logout", controllers.Logout)

	//get current user
	r.Get("/restricted", controllers.Restricted)
	r.Get("/whoami", controllers.SessionRole)

	//accounts
	r.Get("/accounts/list", controllers.GetAccountList)
	r.Get("/accounts", controllers.GetAccount)
	r.Post("/accounts", controllers.CreateAccount)
	r.Get("/accounts/:id", controllers.GetAccountById)
	r.Patch("/accounts/:id", controllers.UpdateAccount)
	r.Delete("/accounts/:id", controllers.DeleteAccount)

	//account-categories
	r.Get("/account-categories/list", controllers.GetAccountCategories)

	//record
	r.Post("/record", controllers.InputRecord)
	r.Get("/record", controllers.GetRecord)
	r.Get("/record/:id", controllers.GetRecordById)
	r.Patch("/record/:id", controllers.UpdateRecord)
	r.Delete("/record/:id", controllers.DeleteRecord)

	//record update history
	r.Get("/record-update-history/:id", controllers.GetRecordUpdateHistory)

	//user
	r.Get("/users", controllers.GetAllUsers)
	r.Post("/users", controllers.CreateUsers)
	r.Get("/users/:id", controllers.GetUserById)
	r.Patch("/users/:id", controllers.UpdateUser)
	r.Delete("/users/:id", controllers.DeleteUser)

	//role
	r.Get("/roles/list", controllers.GetListRoles)
	r.Get("/roles/:id", controllers.GetRoleById)

	//tag
	r.Get("/tags/list", controllers.GetTag)
	r.Get("/tags", controllers.GetTagsPaginated)
	r.Get("/tags/:id", controllers.GetTagById)
	r.Post("/tags", controllers.CreateTag)
	r.Patch("/tags/:id", controllers.UpdateTag)
	r.Delete("/tags/:id", controllers.DeleteTag)

	//company
	r.Get("/company", controllers.GetCompany)
	r.Get("/company/:id", controllers.GetCompanyById)
	r.Patch("/company/:id", controllers.UpdateCompany)

	//dashboard
	r.Get("/dashboard", controllers.GetDashboardData)
	r.Get("/dashboard/grafik", controllers.GetGrafikData)
	r.Get("/dashboard/my-reimburse", controllers.MyReimburses)
	r.Get("/dashboard/total-users", controllers.TotalUsers)
	r.Get("/dashboard/total-companies", controllers.TotalCompany)
	r.Get("/dashboard/saldo", controllers.SaldoDashboard)

	//reimburse
	r.Get("/reimburse", controllers.GetReimburse)
	r.Get("/reimburses-approval", controllers.GetReimburseApproval)
	r.Get("/reimburse/:id", controllers.GetReimburseById)
	r.Post("/reimburse", controllers.InputReimburse)
	r.Delete("/reimburse/:id", controllers.DeleteReimburse)
	r.Patch("/approve-reimburse/:id", controllers.ProcessReimburse)

	//quotes
	r.Get("/quotes", controllers.GetQuotesPagination)
	r.Get("/quotes/:id", controllers.GetQuoteById)
	r.Post("/quotes", controllers.CreateQuote)
	r.Patch("/quotes/:id", controllers.UpdateQuote)
	r.Delete("/quotes/:id", controllers.DeleteQuote)

	//notifications
	r.Get("/my-notifications/:id", controllers.MyNotifications)
	r.Patch("/read-notification/:id", controllers.ReadNotification)

	//file manager
	r.Get("/file-manager/open", controllers.OpenFile)

	r.Get("/report/neraca", controllers.Neraca)
	r.Get("/report/laba-rugi", controllers.LabaRugi)
	r.Get("/report/perubahan-modal", controllers.PerubahanModal)
	r.Get("/report/trial-balance", controllers.TrialBalance)
	r.Get("/report/buku-besar", controllers.BukuBesar)
}
