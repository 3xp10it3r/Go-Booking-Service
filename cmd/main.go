package main

import (
	"log"
	"net/http"

	"github.com/3xp10it3r/Go-Seat-Booking-Service/internal/adapters/redis"
	"github.com/3xp10it3r/Go-Seat-Booking-Service/internal/booking"
	"github.com/3xp10it3r/Go-Seat-Booking-Service/internal/utils"
)

func main() {
	mux := http.NewServeMux()
	portAddr := ":8080"

	log.Printf("Http server running on port %s", portAddr)

	mux.HandleFunc("GET /movies", listMovies)

	mux.Handle("GET /", http.FileServer(http.Dir("static")))

	store := booking.NewRedisStore(redis.NewClient("localhost:6379"))
	svc := booking.NewService(store)
	bookingHandler := booking.NewHandler(svc)

	mux.HandleFunc("GET /movies/{movieID}/seats", bookingHandler.ListSeats)

	if err := http.ListenAndServe(portAddr, mux); err != nil {
		log.Fatal(err)
	}
}

type MovieResponse struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Rows        int    `json:"rows"`
	SeatsPerRow int    `json:"seats_per_row"`
}

var movies = []MovieResponse{
	{ID: "dhurandhar", Title: "Dhurandhar: The Revenge", Rows: 5, SeatsPerRow: 8},
	{ID: "doom", Title: "Doctor Doom", Rows: 4, SeatsPerRow: 6},
}

func listMovies(w http.ResponseWriter, r *http.Request) {
	utils.WriteJSON(w, http.StatusOK, movies)
}
