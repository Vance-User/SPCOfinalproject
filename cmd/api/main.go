package main

import (
	"database/sql"
	"log"
	"net/http"

	"holiday-api/internal/data"
	"holiday-api/internal/handlers"

	_ "github.com/lib/pq"
	"github.com/go-chi/chi/v5"
)

func main() {

	dsn := "host=/var/run/postgresql dbname=holidaysdb user=codespace sslmode=disable"

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}

	app := &handlers.Application{
		Models: data.NewModels(db),
	}

	r := chi.NewRouter()

	// CORS
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			w.Header().Set("Access-Control-Allow-Origin", "*")

			next.ServeHTTP(w, r)
		})
	})

	// 🔥 Serve static files (CSS + JS)
	fs := http.FileServer(http.Dir("./"))
	r.Handle("/static/*", http.StripPrefix("/static/", fs))

	// 🔥 Serve UI at root
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./index.html")
	})

	// API ROUTES
	r.Get("/test", app.TestHandler)
	r.Get("/holidays/month/{month}", app.GetByMonthHandler)
	r.Get("/holidays/today", app.TodayHandler)
	r.Get("/holidays/next", app.NextHolidayHandler)

	r.Get("/holidays/occasions", app.OccasionsHandler)
	r.Get("/holidays/dates", app.DatesHandler)
	r.Get("/holidays/days", app.DaysHandler)
	r.Get("/holidays/next-month", app.NextMonthHandler)
	r.Get("/holidays/year/2026", app.Year2026Handler)

	log.Println("Server running on :4000")
	http.ListenAndServe(":4000", r)
}