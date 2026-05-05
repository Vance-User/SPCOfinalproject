package data

import "database/sql"

type Models struct {
	Holidays HolidayModel
}

func NewModels(db *sql.DB) Models {
	return Models{
		Holidays: HolidayModel{DB: db},
	}
}