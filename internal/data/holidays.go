package data

import (
	"database/sql"
	"time"
)

type Holiday struct {
	ID       int       `json:"id"`
	Day      string    `json:"day"`
	Date     time.Time `json:"date"`
	Occasion string    `json:"occasion"`
}

type HolidayModel struct {
	DB *sql.DB
}

// GET BY MONTH
func (m *HolidayModel) GetByMonth(month int) ([]Holiday, error) {

	query := `
	SELECT id, day, date, occasion
	FROM holidays
	WHERE EXTRACT(MONTH FROM date) = $1
	ORDER BY date
	`

	rows, err := m.DB.Query(query, month)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var holidays []Holiday

	for rows.Next() {
		var h Holiday
		rows.Scan(&h.ID, &h.Day, &h.Date, &h.Occasion)
		holidays = append(holidays, h)
	}

	return holidays, nil
}

// GET NEXT HOLIDAY
func (m *HolidayModel) GetNext() (*Holiday, error) {

	query := `
	SELECT id, day, date, occasion
	FROM holidays
	WHERE date > CURRENT_DATE
	ORDER BY date ASC
	LIMIT 1
	`

	var h Holiday

	err := m.DB.QueryRow(query).Scan(&h.ID, &h.Day, &h.Date, &h.Occasion)
	if err != nil {
		return nil, err
	}

	return &h, nil
}

// TODAY CHECK
func (m *HolidayModel) IsTodayHoliday() (*Holiday, bool, error) {

	query := `
	SELECT id, day, date, occasion
	FROM holidays
	WHERE date = CURRENT_DATE
	`

	var h Holiday

	err := m.DB.QueryRow(query).Scan(&h.ID, &h.Day, &h.Date, &h.Occasion)
	if err != nil {
		return nil, false, nil
	}

	return &h, true, nil
}

// OCCASIONS
func (m *HolidayModel) GetAllOccasions() ([]string, error) {

	rows, err := m.DB.Query(`SELECT occasion FROM holidays ORDER BY date`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []string

	for rows.Next() {
		var v string
		rows.Scan(&v)
		list = append(list, v)
	}

	return list, nil
}

// DATES
func (m *HolidayModel) GetAllDates() ([]string, error) {

	rows, err := m.DB.Query(`SELECT date FROM holidays ORDER BY date`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []string

	for rows.Next() {
		var v string
		rows.Scan(&v)
		list = append(list, v)
	}

	return list, nil
}

// DAYS
func (m *HolidayModel) GetAllDays() ([]string, error) {

	rows, err := m.DB.Query(`SELECT day FROM holidays ORDER BY date`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []string

	for rows.Next() {
		var v string
		rows.Scan(&v)
		list = append(list, v)
	}

	return list, nil
}

// NEXT MONTH
func (m *HolidayModel) GetNextMonth() ([]Holiday, error) {

	query := `
	SELECT id, day, date, occasion
	FROM holidays
	WHERE EXTRACT(MONTH FROM date) = EXTRACT(MONTH FROM CURRENT_DATE) + 1
	ORDER BY date
	`

	rows, err := m.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var holidays []Holiday

	for rows.Next() {
		var h Holiday
		rows.Scan(&h.ID, &h.Day, &h.Date, &h.Occasion)
		holidays = append(holidays, h)
	}

	return holidays, nil
}

// YEAR 2026
func (m *HolidayModel) GetYear2026() ([]Holiday, error) {

	rows, err := m.DB.Query(`
	SELECT id, day, date, occasion
	FROM holidays
	WHERE EXTRACT(YEAR FROM date) = 2026
	ORDER BY date
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var holidays []Holiday

	for rows.Next() {
		var h Holiday
		rows.Scan(&h.ID, &h.Day, &h.Date, &h.Occasion)
		holidays = append(holidays, h)
	}

	return holidays, nil
}