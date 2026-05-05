package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"holiday-api/internal/data"

	"github.com/go-chi/chi/v5"
)

type Application struct {
	Models data.Models
}

func (app *Application) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	js, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(js)
}

// TEST
func (app *Application) TestHandler(w http.ResponseWriter, r *http.Request) {

	month := int(time.Now().Month())
	data, _ := app.Models.Holidays.GetByMonth(month)

	app.writeJSON(w, 200, data)
}

// MONTH PARAM
func (app *Application) GetByMonthHandler(w http.ResponseWriter, r *http.Request) {

	monthStr := chi.URLParam(r, "month")
	month, _ := strconv.Atoi(monthStr)

	data, _ := app.Models.Holidays.GetByMonth(month)

	app.writeJSON(w, 200, data)
}

// TODAY
func (app *Application) TodayHandler(w http.ResponseWriter, r *http.Request) {

	h, isHoliday, _ := app.Models.Holidays.IsTodayHoliday()

	if isHoliday {
		app.writeJSON(w, 200, map[string]interface{}{
			"holiday":  true,
			"occasion": h.Occasion,
			"message":  "🎉 Congratulations. You deserve a break!",
		})
		return
	}

	app.writeJSON(w, 200, map[string]interface{}{
		"holiday": false,
		"message": "😅 I know you need a break, but hold on a bit longer.",
	})
}

// NEXT
func (app *Application) NextHolidayHandler(w http.ResponseWriter, r *http.Request) {

	data, _ := app.Models.Holidays.GetNext()
	app.writeJSON(w, 200, data)
}

// OCCASIONS
func (app *Application) OccasionsHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := app.Models.Holidays.GetAllOccasions()
	app.writeJSON(w, 200, data)
}

// DATES
func (app *Application) DatesHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := app.Models.Holidays.GetAllDates()
	app.writeJSON(w, 200, data)
}

// DAYS
func (app *Application) DaysHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := app.Models.Holidays.GetAllDays()
	app.writeJSON(w, 200, data)
}

// NEXT MONTH
func (app *Application) NextMonthHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := app.Models.Holidays.GetNextMonth()
	app.writeJSON(w, 200, data)
}

// YEAR
func (app *Application) Year2026Handler(w http.ResponseWriter, r *http.Request) {
	data, _ := app.Models.Holidays.GetYear2026()
	app.writeJSON(w, 200, data)
}