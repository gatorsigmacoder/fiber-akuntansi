package database

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/gatorsigmacoder/fiber-akuntansi/src/app/http/models"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/utils"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB // Global variable to hold the database connection

func DatabaseInit() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Can't read environment")
	}

	dbName := os.Getenv("DB_NAME")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s",
		dbHost, dbPort, dbUser, dbPassword, dbName,
	)

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{}) // Assign the connection to the global variable
	if err != nil {
		log.Fatal("Failed to connect to the database:", err)
	}

	if err := DB.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`).Error; err != nil {
		log.Fatalf("Failed to create uuid-ossp extension: %v", err)
	}

	fmt.Println("Successfully connected to the database.")
}

func CreateDatabase() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Can't read environment")
	}

	dbName := os.Getenv("DB_NAME")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")

	dsnRoot := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s",
		dbHost, dbPort, dbUser, dbPassword,
	)

	DB, err = gorm.Open(postgres.Open(dsnRoot), &gorm.Config{}) // Assign the connection to the global variable
	if err != nil {
		log.Fatal("Failed to connect to the database:", err)
	}

	createCmd := fmt.Sprintf("CREATE DATABASE %s", dbName)
	if err := DB.Exec(createCmd).Error; err != nil {
		// Jika error karena sudah ada, bisa diabaikan, tapi handle kemungkinan error lain
		log.Println("Warning during create database:", err)
	}

	fmt.Println("Successfully create database.")
}

func DropTables() {
	err := DB.Migrator().DropTable(
		&models.User{},
		&models.Company{},
		&models.Role{},
		&models.Menu{},
		&models.AccountCategories{},
		&models.Account{},
		&models.Record{},
		&models.Tag{},
		&models.Expense{},
		&models.ResetToken{},
		&models.Reimburse{},
		&models.ApprovedReimburse{},
		&models.Quotes{},
		&models.Notification{},
		&models.RecordUpdateHistory{},
	)
	if err != nil {
		log.Fatal("Failed to drop tables...")
	}

	fmt.Println("Dropped tables successfully")
}

func Migration() {
	err := DB.AutoMigrate(
		&models.User{},
		&models.Company{},
		&models.Role{},
		&models.Menu{},
		&models.AccountCategories{},
		&models.Account{},
		&models.Record{},
		&models.Tag{},
		&models.Expense{},
		&models.ResetToken{},
		&models.Reimburse{},
		&models.ApprovedReimburse{},
		&models.Quotes{},
		&models.Notification{},
		&models.RecordUpdateHistory{},
	)
	if err != nil {
		log.Fatal("Failed to migrate...")
	}

	fmt.Println("Migrated successfully")
}

func RoleSeeder() {
	var menuFront models.Menu
	DB.Where("name = ?", "Dashboard").First(&menuFront)
	var menuJurnalUmum models.Menu
	DB.Where("name = ?", "Jurnal Umum").First(&menuJurnalUmum)
	var menuRecord models.Menu
	DB.Where("name = ?", "Record").First(&menuRecord)
	var menuAccount models.Menu
	DB.Where("name = ?", "Akun").First(&menuAccount)
	var menuReports models.Menu
	DB.Where("name = ?", "Laporan").First(&menuReports)
	var menuProjects models.Menu
	DB.Where("name = ?", "Projects").First(&menuProjects)
	var menuUser models.Menu
	DB.Where("name = ?", "Users").First(&menuUser)
	var menuCompany models.Menu
	DB.Where("name = ?", "Companies").First(&menuCompany)
	var menuQuote models.Menu
	DB.Where("name = ?", "Quotes").First(&menuQuote)
	var menuMembers models.Menu
	DB.Where("name = ?", "Members").First(&menuMembers)
	var menuMenus models.Menu
	DB.Where("name = ?", "Menus").First(&menuMenus)
	var menuReimburse models.Menu
	DB.Where("name = ?", "Reimburse").First(&menuReimburse)
	var menuReimburseApproval models.Menu
	DB.Where("name = ?", "Reimburses Approval").First(&menuReimburseApproval)

	// Create JSON data for Finance role
	aksesFinance := []map[string]interface{}{
		{
			"menu":   menuFront.Name,
			"type":   menuFront.Type,
			"access": []string{"read", "write"},
		},
		{
			"menu":   menuJurnalUmum.Name,
			"type":   menuJurnalUmum.Type,
			"access": []string{"read", "write"},
		},
		{
			"menu":   menuRecord.Name,
			"type":   menuRecord.Type,
			"access": []string{"read", "write"},
		},
		{
			"menu":   menuAccount.Name,
			"type":   menuAccount.Type,
			"access": []string{"read", "write"},
		},
		{
			"menu":   menuProjects.Name,
			"type":   menuProjects.Type,
			"access": []string{"read", "write"},
		},
		{
			"menu":   menuReports.Name,
			"type":   menuReports.Type,
			"access": []string{"read", "write"},
		},
		{
			"menu":   menuReimburseApproval.Name,
			"type":   menuReimburseApproval.Type,
			"access": []string{"read", "write"},
		},
	}

	jsonData0, err := json.Marshal(aksesFinance)
	if err != nil {
		log.Fatal(err)
	}

	// Create JSON data for Admin role
	aksesOwner := []map[string]interface{}{
		{
			"menu":   menuFront.Name,
			"type":   menuFront.Type,
			"access": []string{"read", "write"},
		},
		{
			"menu":   menuMembers.Name,
			"type":   menuMembers.Type,
			"access": []string{"read", "write"},
		},
		{
			"menu":   menuReports.Name,
			"type":   menuReports.Type,
			"access": []string{"read"},
		},
	}

	jsonData1, err := json.Marshal(aksesOwner)
	if err != nil {
		log.Fatal(err)
	}

	// Create JSON data for Admin role
	aksesAdmin := []map[string]interface{}{
		{
			"menu":   menuFront.Name,
			"type":   menuFront.Type,
			"access": []string{"read", "write"},
		},
		{
			"menu":   menuUser.Name,
			"type":   menuUser.Type,
			"access": []string{"read", "write"},
		},
		{
			"menu":   menuMenus.Name,
			"type":   menuMenus.Type,
			"access": []string{"read", "write"},
		},
		{
			"menu":   menuCompany.Name,
			"type":   menuCompany.Type,
			"access": []string{"read", "write"},
		},
		{
			"menu":   menuQuote.Name,
			"type":   menuQuote.Type,
			"access": []string{"read", "write"},
		},
	}

	jsonData2, err := json.Marshal(aksesAdmin)
	if err != nil {
		log.Fatal(err)
	}

	// Create JSON data for Member role
	aksesMember := []map[string]interface{}{
		{
			"menu":   menuFront.Name,
			"type":   menuFront.Type,
			"access": []string{"read", "write"},
		},
		{
			"menu":   menuReimburse.Name,
			"type":   menuReimburse.Type,
			"access": []string{"read", "write"},
		},
	}

	jsonData3, err := json.Marshal(aksesMember)
	if err != nil {
		log.Fatal(err)
	}

	roles := []models.Role{
		{Name: "Finance", Permission: jsonData0},
		{Name: "Owner", Permission: jsonData1},
		{Name: "Admin", Permission: jsonData2},
		{Name: "Member", Permission: jsonData3},
	}

	err = DB.Unscoped().Where("1 = 1").Delete(&models.Role{}).Error
	if err != nil {
		log.Fatalf("Failed to clear roles table: %v", err)
	}

	err = DB.Create(&roles).Error

	if err != nil {
		log.Fatal("Failed to seed role...")
	}

	fmt.Println("Seeded successfully")
}

func MenuSeeder() {
	menus := []models.Menu{
		{Name: "Dashboard", Type: "general"},
		{Name: "Jurnal Umum", Type: "finance"},
		{Name: "Record", Type: "finance"},
		{Name: "Reimburse", Type: "finance"},
		{Name: "Akun", Type: "master data"},
		{Name: "Members", Type: "master data"},
		{Name: "Projects", Type: "master data"},
		{Name: "Menus", Type: "master data"},
		{Name: "Users", Type: "master data"},
		{Name: "Companies", Type: "master data"},
		{Name: "Quotes", Type: "master data"},
		{Name: "Laporan", Type: "finance"},
		{Name: "General Journal", Type: "finance"},
		{Name: "Adjustment Journal", Type: "finance"},
		{Name: "Neraca", Type: "finance"},
		{Name: "Laba Rugi", Type: "finance"},
		{Name: "Perubahan Modal", Type: "finance"},
		{Name: "Trial Balance", Type: "finance"},
		{Name: "Reimburses Approval", Type: "finance"},
	}

	err := DB.Unscoped().Where("1 = 1").Delete(&models.Menu{}).Error
	if err != nil {
		log.Fatalf("Failed to clear menus table: %v", err)
	}

	err = DB.Create(&menus).Error

	if err != nil {
		log.Fatal("Failed to seed role...")
	}

	fmt.Println("Seeded successfully")
}

func UserSeeder() {
	// Create a new user
	hashPassword, err := utils.HashPassword("password")
	if err != nil {
		log.Fatal("Failed to hash password")
	}

	var roleAdmin models.Role
	DB.Where("name = ?", "Admin").First(&roleAdmin)

	var company models.Company
	DB.Where("name = ?", "CV. Segitiga Sama Sisi").First(&company)

	newUser := models.User{
		Name:     "Admin",
		Username: "admin",
		Email:    "toriqra12@gmail.com",
		Password: hashPassword,
		RoleID:   roleAdmin.ID,
	}

	err = DB.Create(&newUser).Error
	if err != nil {
		log.Fatal("Failed to seed user...")
	}

	var roleFinance models.Role
	DB.Where("name = ?", "Finance").First(&roleFinance)

	userFinance := models.User{
		Name:      "Operator Finance",
		Username:  "opfinance",
		Email:     "tariq@sesasi.id",
		Password:  hashPassword,
		RoleID:    roleFinance.ID,
		CompanyID: company.ID,
	}

	err = DB.Create(&userFinance).Error
	if err != nil {
		log.Fatal("Failed to seed user...")
	}

	var roleOwner models.Role
	DB.Where("name = ?", "Owner").First(&roleOwner)

	userOwner := models.User{
		Name:      "Owner",
		Username:  "userowner",
		Email:     "owner@sesasi.id",
		Password:  hashPassword,
		RoleID:    roleOwner.ID,
		CompanyID: company.ID,
	}

	err = DB.Create(&userOwner).Error
	if err != nil {
		log.Fatal("Failed to seed user...")
	}

	var roleMember models.Role
	DB.Where("name = ?", "Member").First(&roleMember)

	userMember := models.User{
		Name:      "Member",
		Username:  "usermember",
		Email:     "member@sesasi.id",
		Password:  hashPassword,
		RoleID:    roleMember.ID,
		CompanyID: company.ID,
	}

	err = DB.Create(&userMember).Error
	if err != nil {
		log.Fatal("Failed to seed user...")
	}
}

func AccountCategoriesSeeder() {
	accountsCategories := []models.AccountCategories{
		{
			Name:  "Harta Lancar",
			Value: "11",
		},
		{
			Name:  "Harta Tetap",
			Value: "12",
		},
		{
			Name:  "Harta Lainnya",
			Value: "13",
		},
		{
			Name:  "Kewajiban Jangka Pendek",
			Value: "21",
		},
		{
			Name:  "Kewajiban Jangka Panjang",
			Value: "22",
		},
		{
			Name:  "Ekuitas",
			Value: "31",
		},
		{
			Name:  "Pendapatan",
			Value: "41",
		},
		{
			Name:  "Pendapatan Lainnya",
			Value: "42",
		},
		{
			Name:  "Beban Operasional",
			Value: "51",
		},
		{
			Name:  "Beban Non-Operasional",
			Value: "52",
		},
		{
			Name:  "Beban Lain-lain",
			Value: "53",
		},
	}

	err := DB.Create(&accountsCategories).Error
	if err != nil {
		log.Fatal("Failed to seed account categories...")
	}
}

func AccountSeeder() {
	var financeUse models.User
	DB.Where("username = ?", "opfinance").First(&financeUse)

	var hartaTetap models.AccountCategories
	DB.Where("name = ?", "Harta Tetap").First(&hartaTetap)

	var hartaLancar models.AccountCategories
	DB.Where("name = ?", "Harta Lancar").First(&hartaLancar)

	var hartaLainnya models.AccountCategories
	DB.Where("name = ?", "Harta Lainnya").First(&hartaLainnya)

	var kewajibanJangkaPendek models.AccountCategories
	DB.Where("name = ?", "Kewajiban Jangka Pendek").First(&kewajibanJangkaPendek)

	var kewajibanJangkaPanjang models.AccountCategories
	DB.Where("name = ?", "Kewajiban Jangka Panjang").First(&kewajibanJangkaPanjang)

	var ekuitas models.AccountCategories
	DB.Where("name = ?", "Ekuitas").First(&ekuitas)

	var pendapatan models.AccountCategories
	DB.Where("name = ?", "Pendapatan").First(&pendapatan)

	var pendapatanLainnya models.AccountCategories
	DB.Where("name = ?", "Pendapatan Lainnya").First(&pendapatanLainnya)

	var bebanOperasional models.AccountCategories
	DB.Where("name = ?", "Beban Operasional").First(&bebanOperasional)

	var bebanNonOperasional models.AccountCategories
	DB.Where("name = ?", "Beban Non-Operasional").First(&bebanNonOperasional)

	var bebanLainLain models.AccountCategories
	DB.Where("name = ?", "Beban Lain-lain").First(&bebanLainLain)

	accounts := []models.Account{
		{
			Name:              "Kas & Bank",
			AccountCode:       "11100",
			IsNative:          true,
			AccountCategoryID: hartaLancar.ID,
		},
		{
			Name:              "Piutang Usaha",
			AccountCode:       "11200",
			IsNative:          true,
			AccountCategoryID: hartaLancar.ID,
		},
		{
			Name:              "Piutang Karyawan",
			AccountCode:       "11300",
			IsNative:          true,
			AccountCategoryID: hartaLancar.ID,
		},
		{
			Name:              "Perlengkapan Kantor",
			AccountCode:       "11400",
			IsNative:          true,
			AccountCategoryID: hartaLancar.ID,
		},
		{
			Name:              "Sewa Dibayar di Muka",
			AccountCode:       "11500",
			IsNative:          true,
			AccountCategoryID: hartaLancar.ID,
		},
		{
			Name:              "Petty Cash",
			AccountCode:       "11600",
			IsNative:          true,
			AccountCategoryID: hartaLancar.ID,
		},
		{
			Name:              "Peralatan Kantor",
			AccountCode:       "12100",
			IsNative:          true,
			AccountCategoryID: hartaTetap.ID,
		},
		{
			Name:              "Akumulasi Penyusutan Peralatan",
			AccountCode:       "12200",
			IsNative:          true,
			AccountCategoryID: hartaTetap.ID,
		},
		{
			Name:              "Investasi",
			AccountCode:       "13100",
			IsNative:          true,
			AccountCategoryID: hartaLainnya.ID,
		},
		{
			Name:              "Utang Usaha",
			AccountCode:       "21100",
			IsNative:          true,
			AccountCategoryID: kewajibanJangkaPendek.ID,
		},
		{
			Name:              "Utang Gaji",
			AccountCode:       "21200",
			IsNative:          true,
			AccountCategoryID: kewajibanJangkaPendek.ID,
		},
		{
			Name:              "Utang Pajak",
			AccountCode:       "21300",
			IsNative:          true,
			AccountCategoryID: kewajibanJangkaPendek.ID,
		},
		{
			Name:              "Utang Bunga",
			AccountCode:       "21400",
			IsNative:          true,
			AccountCategoryID: kewajibanJangkaPendek.ID,
		},
		{
			Name:              "Utang PPN",
			AccountCode:       "21500",
			IsNative:          true,
			AccountCategoryID: kewajibanJangkaPendek.ID,
		},
		{
			Name:              "PPN Keluaran",
			AccountCode:       "21600",
			IsNative:          true,
			AccountCategoryID: kewajibanJangkaPendek.ID,
		},
		{
			Name:              "PPN Masukan",
			AccountCode:       "21700",
			IsNative:          true,
			AccountCategoryID: kewajibanJangkaPendek.ID,
		},
		{
			Name:              "Pph Pasal 22",
			AccountCode:       "21800",
			IsNative:          true,
			AccountCategoryID: kewajibanJangkaPendek.ID,
		},
		{
			Name:              "Pph Pasal 23",
			AccountCode:       "21900",
			IsNative:          true,
			AccountCategoryID: kewajibanJangkaPendek.ID,
		},
		{
			Name:              "Pph pasal 4 ayat 2",
			AccountCode:       "22000",
			IsNative:          true,
			AccountCategoryID: kewajibanJangkaPanjang.ID,
		},
		{
			Name:              "Modal Pemilik",
			AccountCode:       "31100",
			IsNative:          true,
			AccountCategoryID: ekuitas.ID,
		},
		{
			Name:              "Prive",
			AccountCode:       "31200",
			IsNative:          true,
			AccountCategoryID: ekuitas.ID,
		},
		{
			Name:              "Pendapatan Jasa",
			AccountCode:       "41100",
			IsNative:          true,
			AccountCategoryID: pendapatan.ID,
		},
		{
			Name:              "Pendapatan Usaha",
			AccountCode:       "41200",
			IsNative:          true,
			AccountCategoryID: pendapatan.ID,
		},
		{
			Name:              "Pendapatan Bunga",
			AccountCode:       "41300",
			IsNative:          true,
			AccountCategoryID: pendapatan.ID,
		},
		{
			Name:              "Pendapatan Lain-lain",
			AccountCode:       "42000",
			IsNative:          true,
			AccountCategoryID: pendapatanLainnya.ID,
		},
		{
			Name:              "Biaya Pengerjaan Project",
			AccountCode:       "51100",
			IsNative:          true,
			AccountCategoryID: bebanOperasional.ID,
		},
		{
			Name:              "Beban Gaji dan Upah",
			AccountCode:       "51200",
			IsNative:          true,
			AccountCategoryID: bebanOperasional.ID,
		},
		{
			Name:              "Beban Pajak Rek. Bank",
			AccountCode:       "51300",
			IsNative:          true,
			AccountCategoryID: bebanOperasional.ID,
		},
		{
			Name:              "Beban Bunga",
			AccountCode:       "51400",
			IsNative:          true,
			AccountCategoryID: bebanOperasional.ID,
		},
		{
			Name:              "Beban Adm. Bank",
			AccountCode:       "51500",
			IsNative:          true,
			AccountCategoryID: bebanOperasional.ID,
		},
		{
			Name:              "Beban Asuransi",
			AccountCode:       "51600",
			IsNative:          true,
			AccountCategoryID: bebanOperasional.ID,
		},
		{
			Name:              "Beban Perjalanan Dinas",
			AccountCode:       "51700",
			IsNative:          true,
			AccountCategoryID: bebanOperasional.ID,
		},
		{
			Name:              "Beban Listrik",
			AccountCode:       "51800",
			IsNative:          true,
			AccountCategoryID: bebanOperasional.ID,
		},
		{
			Name:              "Beban Internet",
			AccountCode:       "51900",
			IsNative:          true,
			AccountCategoryID: bebanOperasional.ID,
		},
		{
			Name:              "Sumbangan",
			AccountCode:       "52000",
			IsNative:          true,
			AccountCategoryID: bebanNonOperasional.ID,
		},
		{
			Name:              "Bonus",
			AccountCode:       "52100",
			IsNative:          true,
			AccountCategoryID: bebanNonOperasional.ID,
		},
		{
			Name:              "THR",
			AccountCode:       "52200",
			IsNative:          true,
			AccountCategoryID: bebanNonOperasional.ID,
		},
		{
			Name:              "Beban Air Galon dan Laundry",
			AccountCode:       "52300",
			IsNative:          true,
			AccountCategoryID: bebanNonOperasional.ID,
		},
		{
			Name:              "Beban Sampah",
			AccountCode:       "52400",
			IsNative:          true,
			AccountCategoryID: bebanNonOperasional.ID,
		},
		{
			Name:              "Beban Lain-lain",
			AccountCode:       "53000",
			IsNative:          true,
			AccountCategoryID: bebanLainLain.ID,
		},
	}

	err := DB.Create(&accounts).Error
	if err != nil {
		log.Fatal("Failed to seed account...")
	}
}

func TagSeeder() {
	var financeUse models.User
	DB.Where("username = ?", "opfinance").First(&financeUse)

	tags := []models.Tag{
		{
			UserId: financeUse.ID,
			Name:   "Project A",
		},
		{
			UserId: financeUse.ID,
			Name:   "Project B",
		},
		{
			UserId: financeUse.ID,
			Name:   "Project C",
		},
		{
			UserId: financeUse.ID,
			Name:   "Umum",
		},
	}

	err := DB.Create(&tags).Error
	if err != nil {
		log.Fatal("Failed to seed tags...")
	}
}

func CompanySeeder() {
	company := models.Company{
		Name:    "CV. Segitiga Sama Sisi",
		Phone:   "022222222",
		Address: "Gang Kenaga, Dn. Kayen",
		Email:   "sesasi@mail.id",
	}

	err := DB.Create(&company).Error
	if err != nil {
		log.Fatal("Failed to seed company...")
	}
}

func QuoteSeeder() {
	quotes := []models.Quotes{
		{
			Author:    "Al-Khawarizmi",
			Quote:     "When I consider what people generally want in calculating, I found that it always is a number.",
			DayPlayed: "1",
		},
		{
			Author:    "Warren Buffett",
			Quote:     "Rule No. 1 : Never lose money. Rule No. 2 : Never forget Rule No. 1.",
			DayPlayed: "2",
		},
		{
			Author:    "Sun Tzu, The Art of War",
			Quote:     "Supreme excellence consists of breaking the enemy's resistance without fighting.",
			DayPlayed: "3",
		},
		{
			Author:    "J.M. Barrie",
			Quote:     "We are all failures- at least the best of us are.",
			DayPlayed: "4",
		},
		{
			Author:    "Thomas A. Edison",
			Quote:     "The three great essentials to achieve anything worthwhile are, first, hard work; second, stick-to-itiveness; third, common sense.",
			DayPlayed: "5",
		},
		{
			Author:    "Jason Mraz",
			Quote:     "You’re not obligated to win. You’re obligated to keep trying. To the best you can do everyday.",
			DayPlayed: "6",
		},
		{
			Author:    "Robert T. Kiyosaki, Rich Dad, Poor Dad",
			Quote:     "Winners are not afraid of losing. But losers are. Failure is part of the process of success. People who avoid failure also avoid success.",
			DayPlayed: "7",
		},
	}
	err := DB.Create(&quotes).Error
	if err != nil {
		log.Fatal("Failed to seed quotes...")
	}
}
