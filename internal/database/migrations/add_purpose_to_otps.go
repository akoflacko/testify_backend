package migrations

import "gorm.io/gorm"

func AddPurposeToOTPs(
	db *gorm.DB,
) {
	// Add the Purpose column with a default value
	if err := db.Migrator().AddColumn("otps", "purpose"); err != nil {
		panic(err)
	}
}
