package main

import "github.com/gatorsigmacoder/fiber-akuntansi/src/database"

func main() {
	database.DatabaseInit()

	database.DropTables()
	// Inisialisasi Migration
	database.Migration()

	database.MenuSeeder()
	database.RoleSeeder()
	database.CompanySeeder()
	database.UserSeeder()
	database.AccountCategoriesSeeder()
	database.AccountSeeder()
	database.TagSeeder()
	database.QuoteSeeder()
}
