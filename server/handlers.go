package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// === TRIPS ===

func handleTrips(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		listTrips(w, r)
	case http.MethodPost:
		createTrip(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func handleTripByID(w http.ResponseWriter, r *http.Request) {
	idStr, ok := parseID(r.URL.Path, "/api/trips")
	if !ok {
		writeError(w, http.StatusBadRequest, "missing trip id")
		return
	}

	suffix := parseSuffix(r.URL.Path, "/api/trips")

	// Sub-resource routes: /api/trips/:id/flights, /api/trips/:id/lodgings, etc.
	switch {
	case suffix == "flights" && r.Method == http.MethodPost:
		createFlight(w, r, idStr)
		return
	case suffix == "lodgings" && r.Method == http.MethodPost:
		createLodging(w, r, idStr)
		return
	case suffix == "events" && r.Method == http.MethodPost:
		createEvent(w, r, idStr)
		return
	case suffix == "tours" && r.Method == http.MethodPost:
		createTour(w, r, idStr)
		return
	case suffix != "":
		writeError(w, http.StatusNotFound, "not found")
		return
	}

	switch r.Method {
	case http.MethodGet:
		getTrip(w, r, idStr)
	case http.MethodPut:
		updateTrip(w, r, idStr)
	case http.MethodDelete:
		deleteTrip(w, r, idStr)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func listTrips(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name, start, end, destination FROM trips ORDER BY start DESC")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	var trips []Trip
	for rows.Next() {
		var t Trip
		if err := rows.Scan(&t.ID, &t.Name, &t.Start, &t.End, &t.Destination); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if err := loadTripSubItems(&t); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		trips = append(trips, t)
	}
	if trips == nil {
		trips = []Trip{}
	}
	writeJSON(w, http.StatusOK, trips)
}

func getTrip(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid trip id")
		return
	}

	var t Trip
	err = db.QueryRow("SELECT id, name, start, end, destination FROM trips WHERE id = ?", id).Scan(
		&t.ID, &t.Name, &t.Start, &t.End, &t.Destination)
	if err != nil {
		writeError(w, http.StatusNotFound, "trip not found")
		return
	}

	if err := loadTripSubItems(&t); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, t)
}

func createTrip(w http.ResponseWriter, r *http.Request) {
	var input TripInput
	if err := jsonOrError(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	result, err := db.Exec("INSERT INTO trips (name, start, end, destination) VALUES (?, ?, ?, ?)",
		input.Name, input.Start, input.End, input.Destination)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	newID, _ := result.LastInsertId()
	t := Trip{ID: newID, Name: input.Name, Start: input.Start, End: input.End, Destination: input.Destination}
	t.Flights = []Flight{}
	t.Lodgings = []Lodging{}
	t.Events = []Event{}
	t.Tours = []Tour{}
	writeJSON(w, http.StatusCreated, t)
}

func updateTrip(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid trip id")
		return
	}

	var input TripInput
	if err := jsonOrError(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	res, err := db.Exec("UPDATE trips SET name=?, start=?, end=?, destination=? WHERE id=?",
		input.Name, input.Start, input.End, input.Destination, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeError(w, http.StatusNotFound, "trip not found")
		return
	}

	var t Trip
	db.QueryRow("SELECT id, name, start, end, destination FROM trips WHERE id = ?", id).Scan(
		&t.ID, &t.Name, &t.Start, &t.End, &t.Destination)
	loadTripSubItems(&t)
	writeJSON(w, http.StatusOK, t)
}

func deleteTrip(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid trip id")
		return
	}

	res, err := db.Exec("DELETE FROM trips WHERE id = ?", id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeError(w, http.StatusNotFound, "trip not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func loadTripSubItems(t *Trip) error {
	// Flights
	rows, err := db.Query("SELECT id, trip_id, airline, flight_no, depart_airport, arrive_airport, depart_time, arrive_time, confirmation FROM flights WHERE trip_id = ? ORDER BY depart_time", t.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	t.Flights = []Flight{}
	for rows.Next() {
		var f Flight
		if err := rows.Scan(&f.ID, &f.TripID, &f.Airline, &f.FlightNo, &f.DepartAirport, &f.ArriveAirport, &f.DepartTime, &f.ArriveTime, &f.Confirmation); err != nil {
			return err
		}
		t.Flights = append(t.Flights, f)
	}

	// Lodgings
	rows2, err := db.Query("SELECT id, trip_id, checkin, checkout, confirmation, hotel_name, address FROM lodgings WHERE trip_id = ? ORDER BY checkin", t.ID)
	if err != nil {
		return err
	}
	defer rows2.Close()
	t.Lodgings = []Lodging{}
	for rows2.Next() {
		var l Lodging
		if err := rows2.Scan(&l.ID, &l.TripID, &l.Checkin, &l.Checkout, &l.Confirmation, &l.HotelName, &l.Address); err != nil {
			return err
		}
		t.Lodgings = append(t.Lodgings, l)
	}

	// Events
	rows3, err := db.Query("SELECT id, trip_id, type, start, end, name, place_name, address FROM events WHERE trip_id = ? ORDER BY start", t.ID)
	if err != nil {
		return err
	}
	defer rows3.Close()
	t.Events = []Event{}
	for rows3.Next() {
		var e Event
		if err := rows3.Scan(&e.ID, &e.TripID, &e.Type, &e.Start, &e.End, &e.Name, &e.PlaceName, &e.Address); err != nil {
			return err
		}
		t.Events = append(t.Events, e)
	}

	// Tours
	rows4, err := db.Query("SELECT id, trip_id, type, start, end, name, confirmation, start_location, end_location FROM tours WHERE trip_id = ? ORDER BY start", t.ID)
	if err != nil {
		return err
	}
	defer rows4.Close()
	t.Tours = []Tour{}
	for rows4.Next() {
		var to Tour
		if err := rows4.Scan(&to.ID, &to.TripID, &to.Type, &to.Start, &to.End, &to.Name, &to.Confirmation, &to.StartLocation, &to.EndLocation); err != nil {
			return err
		}
		t.Tours = append(t.Tours, to)
	}

	return nil
}

// === FLIGHTS ===

func createFlight(w http.ResponseWriter, r *http.Request, tripIDStr string) {
	tripID, err := strconv.ParseInt(tripIDStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid trip id")
		return
	}

	var input FlightInput
	if err := jsonOrError(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	result, err := db.Exec("INSERT INTO flights (trip_id, airline, flight_no, depart_airport, arrive_airport, depart_time, arrive_time, confirmation) VALUES (?,?,?,?,?,?,?,?)",
		tripID, input.Airline, input.FlightNo, input.DepartAirport, input.ArriveAirport, input.DepartTime, input.ArriveTime, input.Confirmation)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	newID, _ := result.LastInsertId()
	f := Flight{ID: newID, TripID: tripID, Airline: input.Airline, FlightNo: input.FlightNo,
		DepartAirport: input.DepartAirport, ArriveAirport: input.ArriveAirport,
		DepartTime: input.DepartTime, ArriveTime: input.ArriveTime, Confirmation: input.Confirmation}
	writeJSON(w, http.StatusCreated, f)
}

func handleFlightByID(w http.ResponseWriter, r *http.Request) {
	idStr, ok := parseID(r.URL.Path, "/api/flights")
	if !ok {
		writeError(w, http.StatusBadRequest, "missing flight id")
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid flight id")
		return
	}

	switch r.Method {
	case http.MethodPut:
		var input FlightInput
		if err := jsonOrError(r, &input); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		res, err := db.Exec("UPDATE flights SET airline=?, flight_no=?, depart_airport=?, arrive_airport=?, depart_time=?, arrive_time=?, confirmation=? WHERE id=?",
			input.Airline, input.FlightNo, input.DepartAirport, input.ArriveAirport, input.DepartTime, input.ArriveTime, input.Confirmation, id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			writeError(w, http.StatusNotFound, "flight not found")
			return
		}
		var f Flight
		db.QueryRow("SELECT id, trip_id, airline, flight_no, depart_airport, arrive_airport, depart_time, arrive_time, confirmation FROM flights WHERE id=?", id).Scan(
			&f.ID, &f.TripID, &f.Airline, &f.FlightNo, &f.DepartAirport, &f.ArriveAirport, &f.DepartTime, &f.ArriveTime, &f.Confirmation)
		writeJSON(w, http.StatusOK, f)

	case http.MethodDelete:
		res, err := db.Exec("DELETE FROM flights WHERE id=?", id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			writeError(w, http.StatusNotFound, "flight not found")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// === LODGINGS ===

func createLodging(w http.ResponseWriter, r *http.Request, tripIDStr string) {
	tripID, err := strconv.ParseInt(tripIDStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid trip id")
		return
	}

	var input LodgingInput
	if err := jsonOrError(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	result, err := db.Exec("INSERT INTO lodgings (trip_id, checkin, checkout, confirmation, hotel_name, address) VALUES (?,?,?,?,?,?)",
		tripID, input.Checkin, input.Checkout, input.Confirmation, input.HotelName, input.Address)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	newID, _ := result.LastInsertId()
	l := Lodging{ID: newID, TripID: tripID, Checkin: input.Checkin, Checkout: input.Checkout,
		Confirmation: input.Confirmation, HotelName: input.HotelName, Address: input.Address}
	writeJSON(w, http.StatusCreated, l)
}

func handleLodgingByID(w http.ResponseWriter, r *http.Request) {
	idStr, ok := parseID(r.URL.Path, "/api/lodgings")
	if !ok {
		writeError(w, http.StatusBadRequest, "missing lodging id")
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid lodging id")
		return
	}

	switch r.Method {
	case http.MethodPut:
		var input LodgingInput
		if err := jsonOrError(r, &input); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		res, err := db.Exec("UPDATE lodgings SET checkin=?, checkout=?, confirmation=?, hotel_name=?, address=? WHERE id=?",
			input.Checkin, input.Checkout, input.Confirmation, input.HotelName, input.Address, id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			writeError(w, http.StatusNotFound, "lodging not found")
			return
		}
		var l Lodging
		db.QueryRow("SELECT id, trip_id, checkin, checkout, confirmation, hotel_name, address FROM lodgings WHERE id=?", id).Scan(
			&l.ID, &l.TripID, &l.Checkin, &l.Checkout, &l.Confirmation, &l.HotelName, &l.Address)
		writeJSON(w, http.StatusOK, l)

	case http.MethodDelete:
		res, err := db.Exec("DELETE FROM lodgings WHERE id=?", id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			writeError(w, http.StatusNotFound, "lodging not found")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// === EVENTS ===

func createEvent(w http.ResponseWriter, r *http.Request, tripIDStr string) {
	tripID, err := strconv.ParseInt(tripIDStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid trip id")
		return
	}

	var input EventInput
	if err := jsonOrError(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	result, err := db.Exec("INSERT INTO events (trip_id, type, start, end, name, place_name, address) VALUES (?,?,?,?,?,?,?)",
		tripID, input.Type, input.Start, input.End, input.Name, input.PlaceName, input.Address)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	newID, _ := result.LastInsertId()
	e := Event{ID: newID, TripID: tripID, Type: input.Type, Start: input.Start, End: input.End,
		Name: input.Name, PlaceName: input.PlaceName, Address: input.Address}
	writeJSON(w, http.StatusCreated, e)
}

func handleEventByID(w http.ResponseWriter, r *http.Request) {
	idStr, ok := parseID(r.URL.Path, "/api/events")
	if !ok {
		writeError(w, http.StatusBadRequest, "missing event id")
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid event id")
		return
	}

	switch r.Method {
	case http.MethodPut:
		var input EventInput
		if err := jsonOrError(r, &input); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		res, err := db.Exec("UPDATE events SET type=?, start=?, end=?, name=?, place_name=?, address=? WHERE id=?",
			input.Type, input.Start, input.End, input.Name, input.PlaceName, input.Address, id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			writeError(w, http.StatusNotFound, "event not found")
			return
		}
		var e Event
		db.QueryRow("SELECT id, trip_id, type, start, end, name, place_name, address FROM events WHERE id=?", id).Scan(
			&e.ID, &e.TripID, &e.Type, &e.Start, &e.End, &e.Name, &e.PlaceName, &e.Address)
		writeJSON(w, http.StatusOK, e)

	case http.MethodDelete:
		res, err := db.Exec("DELETE FROM events WHERE id=?", id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			writeError(w, http.StatusNotFound, "event not found")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// === TOURS ===

func createTour(w http.ResponseWriter, r *http.Request, tripIDStr string) {
	tripID, err := strconv.ParseInt(tripIDStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid trip id")
		return
	}

	var input TourInput
	if err := jsonOrError(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	result, err := db.Exec("INSERT INTO tours (trip_id, type, start, end, name, confirmation, start_location, end_location) VALUES (?,?,?,?,?,?,?,?)",
		tripID, input.Type, input.Start, input.End, input.Name, input.Confirmation, input.StartLocation, input.EndLocation)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	newID, _ := result.LastInsertId()
	to := Tour{ID: newID, TripID: tripID, Type: input.Type, Start: input.Start, End: input.End,
		Name: input.Name, Confirmation: input.Confirmation, StartLocation: input.StartLocation, EndLocation: input.EndLocation}
	writeJSON(w, http.StatusCreated, to)
}

func handleTourByID(w http.ResponseWriter, r *http.Request) {
	idStr, ok := parseID(r.URL.Path, "/api/tours")
	if !ok {
		writeError(w, http.StatusBadRequest, "missing tour id")
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid tour id")
		return
	}

	switch r.Method {
	case http.MethodPut:
		var input TourInput
		if err := jsonOrError(r, &input); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		res, err := db.Exec("UPDATE tours SET type=?, start=?, end=?, name=?, confirmation=?, start_location=?, end_location=? WHERE id=?",
			input.Type, input.Start, input.End, input.Name, input.Confirmation, input.StartLocation, input.EndLocation, id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			writeError(w, http.StatusNotFound, "tour not found")
			return
		}
		var to Tour
		db.QueryRow("SELECT id, trip_id, type, start, end, name, confirmation, start_location, end_location FROM tours WHERE id=?", id).Scan(
			&to.ID, &to.TripID, &to.Type, &to.Start, &to.End, &to.Name, &to.Confirmation, &to.StartLocation, &to.EndLocation)
		writeJSON(w, http.StatusOK, to)

	case http.MethodDelete:
		res, err := db.Exec("DELETE FROM tours WHERE id=?", id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			writeError(w, http.StatusNotFound, "tour not found")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// === STATS ===

func handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var stats Stats
	stats.Airlines = make(map[string]int)
	stats.Destinations = make(map[string]int)
	stats.TripsByYear = make(map[string]int)
	stats.FlightsByYear = make(map[string]int)

	db.QueryRow("SELECT COUNT(*) FROM trips").Scan(&stats.TotalTrips)
	db.QueryRow("SELECT COUNT(*) FROM flights").Scan(&stats.TotalFlights)
	db.QueryRow("SELECT COUNT(*) FROM lodgings").Scan(&stats.TotalLodgings)
	db.QueryRow("SELECT COUNT(*) FROM events").Scan(&stats.TotalEvents)
	db.QueryRow("SELECT COUNT(*) FROM tours").Scan(&stats.TotalTours)

	// Airlines
	rows, _ := db.Query("SELECT airline, COUNT(*) FROM flights WHERE airline != '' GROUP BY airline ORDER BY COUNT(*) DESC")
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var name string
			var cnt int
			rows.Scan(&name, &cnt)
			stats.Airlines[name] = cnt
		}
	}

	// Destinations
	rows2, _ := db.Query("SELECT destination, COUNT(*) FROM trips WHERE destination != '' GROUP BY destination ORDER BY COUNT(*) DESC")
	if rows2 != nil {
		defer rows2.Close()
		for rows2.Next() {
			var name string
			var cnt int
			rows2.Scan(&name, &cnt)
			stats.Destinations[name] = cnt
		}
	}

	// Trips by year
	rows3, _ := db.Query("SELECT SUBSTR(start, 1, 4) as yr, COUNT(*) FROM trips WHERE start != '' GROUP BY yr ORDER BY yr")
	if rows3 != nil {
		defer rows3.Close()
		for rows3.Next() {
			var yr string
			var cnt int
			rows3.Scan(&yr, &cnt)
			stats.TripsByYear[yr] = cnt
		}
	}

	// Flights by year
	rows4, _ := db.Query("SELECT SUBSTR(depart_time, 1, 4) as yr, COUNT(*) FROM flights WHERE depart_time != '' GROUP BY yr ORDER BY yr")
	if rows4 != nil {
		defer rows4.Close()
		for rows4.Next() {
			var yr string
			var cnt int
			rows4.Scan(&yr, &cnt)
			stats.FlightsByYear[yr] = cnt
		}
	}

	// Unique airports
	airportSet := make(map[string]bool)
	rows5, _ := db.Query("SELECT DISTINCT depart_airport FROM flights WHERE depart_airport != '' UNION SELECT DISTINCT arrive_airport FROM flights WHERE arrive_airport != ''")
	if rows5 != nil {
		defer rows5.Close()
		for rows5.Next() {
			var code string
			rows5.Scan(&code)
			airportSet[code] = true
		}
	}
	stats.UniqueAirports = make([]string, 0, len(airportSet))
	for code := range airportSet {
		stats.UniqueAirports = append(stats.UniqueAirports, code)
	}

	writeJSON(w, http.StatusOK, stats)
}

// === PARSE EMAIL ===

func handleParseEmail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req struct {
		RawEmail string `json:"raw_email"`
	}
	if err := jsonOrError(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if strings.TrimSpace(req.RawEmail) == "" {
		writeError(w, http.StatusBadRequest, "raw_email is required")
		return
	}

	result := parseEmailText(req.RawEmail)
	writeJSON(w, http.StatusOK, result)
}

// === CHECK DUPLICATE ===

// DupCheckRequest is the JSON body for POST /api/check-duplicate
type DupCheckRequest struct {
	Confirmation  string `json:"confirmation"`
	FlightNo      string `json:"flightNo"`
	Airline       string `json:"airline"`
	DepartAirport string `json:"departAirport"`
	ArriveAirport string `json:"arriveAirport"`
	DepartTime    string `json:"departTime"`
	HotelName     string `json:"hotelName"`
	Checkin       string `json:"checkin"`
	TripName      string `json:"tripName"`
	Destination   string `json:"destination"`
}

// DupMatch represents a single duplicate match found
type DupMatch struct {
	Type       string `json:"type"`
	TripID     int64  `json:"tripId"`
	TripName   string `json:"tripName"`
	ItemID     int64  `json:"itemId,omitempty"`
	MatchField string `json:"matchField"`
	MatchValue string `json:"matchValue"`
}

// DupCheckResponse is the JSON response from POST /api/check-duplicate
type DupCheckResponse struct {
	IsDuplicate bool       `json:"isDuplicate"`
	Matches     []DupMatch `json:"matches"`
}

func handleCheckDuplicate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req DupCheckRequest
	if err := jsonOrError(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := checkDuplicate(req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// checkDuplicate runs duplicate-detection logic and returns the result.
// It can be called from handlers or internally.
func checkDuplicate(req DupCheckRequest) (DupCheckResponse, error) {
	resp := DupCheckResponse{Matches: []DupMatch{}}

	// 1. Confirmation match (flights and lodgings)
	if strings.TrimSpace(req.Confirmation) != "" {
		conf := strings.TrimSpace(req.Confirmation)

		// Check flights.confirmation (case-insensitive)
		rows, err := db.Query(`
			SELECT f.id, f.trip_id, f.confirmation, t.name
			FROM flights f
			JOIN trips t ON t.id = f.trip_id
			WHERE UPPER(f.confirmation) = UPPER(?)`, conf)
		if err != nil {
			return resp, err
		}
		defer rows.Close()
		for rows.Next() {
			var m DupMatch
			var matchVal string
			if err := rows.Scan(&m.ItemID, &m.TripID, &matchVal, &m.TripName); err != nil {
				return resp, err
			}
			m.Type = "flight"
			m.MatchField = "confirmation"
			m.MatchValue = matchVal
			resp.Matches = append(resp.Matches, m)
		}

		// Check lodgings.confirmation (case-insensitive)
		rows2, err := db.Query(`
			SELECT l.id, l.trip_id, l.confirmation, t.name
			FROM lodgings l
			JOIN trips t ON t.id = l.trip_id
			WHERE UPPER(l.confirmation) = UPPER(?)`, conf)
		if err != nil {
			return resp, err
		}
		defer rows2.Close()
		for rows2.Next() {
			var m DupMatch
			var matchVal string
			if err := rows2.Scan(&m.ItemID, &m.TripID, &matchVal, &m.TripName); err != nil {
				return resp, err
			}
			m.Type = "lodging"
			m.MatchField = "confirmation"
			m.MatchValue = matchVal
			resp.Matches = append(resp.Matches, m)
		}
	}

	// 2. Airline + flightNo + departTime exact match
	if strings.TrimSpace(req.Airline) != "" && strings.TrimSpace(req.FlightNo) != "" && strings.TrimSpace(req.DepartTime) != "" {
		rows, err := db.Query(`
			SELECT f.id, f.trip_id, t.name
			FROM flights f
			JOIN trips t ON t.id = f.trip_id
			WHERE UPPER(f.airline) = UPPER(?)
			  AND f.flight_no = ?
			  AND f.depart_time = ?`,
			strings.TrimSpace(req.Airline),
			strings.TrimSpace(req.FlightNo),
			strings.TrimSpace(req.DepartTime))
		if err != nil {
			return resp, err
		}
		defer rows.Close()
		for rows.Next() {
			var m DupMatch
			if err := rows.Scan(&m.ItemID, &m.TripID, &m.TripName); err != nil {
				return resp, err
			}
			// Avoid adding if already matched by confirmation
			alreadyMatched := false
			for _, existing := range resp.Matches {
				if existing.Type == "flight" && existing.ItemID == m.ItemID {
					alreadyMatched = true
					break
				}
			}
			if !alreadyMatched {
				m.Type = "flight"
				m.MatchField = "airline+flightNo+departTime"
				m.MatchValue = strings.TrimSpace(req.Airline) + " " + strings.TrimSpace(req.FlightNo) + " " + strings.TrimSpace(req.DepartTime)
				resp.Matches = append(resp.Matches, m)
			}
		}
	}

	// 3. HotelName + checkin fuzzy match
	if strings.TrimSpace(req.HotelName) != "" && strings.TrimSpace(req.Checkin) != "" {
		namePattern := "%" + strings.TrimSpace(req.HotelName) + "%"
		// Match checkin date (first 10 chars to compare date portion only)
		checkinDate := strings.TrimSpace(req.Checkin)
		if len(checkinDate) > 10 {
			checkinDate = checkinDate[:10]
		}
		rows, err := db.Query(`
			SELECT l.id, l.trip_id, l.hotel_name, t.name
			FROM lodgings l
			JOIN trips t ON t.id = l.trip_id
			WHERE l.hotel_name LIKE ? COLLATE NOCASE
			  AND SUBSTR(l.checkin, 1, 10) = ?`,
			namePattern, checkinDate)
		if err != nil {
			return resp, err
		}
		defer rows.Close()
		for rows.Next() {
			var m DupMatch
			var hotelName string
			if err := rows.Scan(&m.ItemID, &m.TripID, &hotelName, &m.TripName); err != nil {
				return resp, err
			}
			// Avoid adding if already matched by confirmation
			alreadyMatched := false
			for _, existing := range resp.Matches {
				if existing.Type == "lodging" && existing.ItemID == m.ItemID {
					alreadyMatched = true
					break
				}
			}
			if !alreadyMatched {
				m.Type = "lodging"
				m.MatchField = "hotelName+checkin"
				m.MatchValue = hotelName + " @ " + checkinDate
				resp.Matches = append(resp.Matches, m)
			}
		}
	}

	// 4. Destination + date overlap for trips
	if strings.TrimSpace(req.Destination) != "" && strings.TrimSpace(req.Checkin) != "" {
		// Use checkin as the start date proxy; we check for overlapping trips
		startDate := strings.TrimSpace(req.Checkin)
		if len(startDate) > 10 {
			startDate = startDate[:10]
		}
		destPattern := "%" + strings.TrimSpace(req.Destination) + "%"
		rows, err := db.Query(`
			SELECT t.id, t.name, t.destination
			FROM trips t
			WHERE t.destination LIKE ? COLLATE NOCASE
			  AND SUBSTR(t.start, 1, 10) <= ?
			  AND SUBSTR(t.end, 1, 10) >= ?`,
			destPattern, startDate, startDate)
		if err != nil {
			return resp, err
		}
		defer rows.Close()
		for rows.Next() {
			var m DupMatch
			var dest string
			if err := rows.Scan(&m.TripID, &m.TripName, &dest); err != nil {
				return resp, err
			}
			m.Type = "trip"
			m.MatchField = "destination+dates"
			m.MatchValue = dest + " @ " + startDate
			resp.Matches = append(resp.Matches, m)
		}
	}

	resp.IsDuplicate = len(resp.Matches) > 0
	return resp, nil
}

// === PROCESS EMAIL ===

// ProcessEmailResponse is the response from POST /api/process-email
type AnnotatedFlight struct {
	ParsedFlight
	IsDuplicate bool   `json:"isDuplicate"`
	DuplicateOf string `json:"duplicateOf,omitempty"`
}

type AnnotatedLodging struct {
	ParsedLodging
	IsDuplicate bool   `json:"isDuplicate"`
	DuplicateOf string `json:"duplicateOf,omitempty"`
}

type AnnotatedTrip struct {
	Destination string `json:"destination,omitempty"`
	Start       string `json:"start,omitempty"`
	End         string `json:"end,omitempty"`
	IsDuplicate bool   `json:"isDuplicate"`
	DuplicateOf string `json:"duplicateOf,omitempty"`
}

type ProcessEmailResponse struct {
	Flights  []AnnotatedFlight  `json:"flights"`
	Lodgings []AnnotatedLodging `json:"lodgings"`
	Trip     *AnnotatedTrip     `json:"trip,omitempty"`
}

func handleProcessEmail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req struct {
		RawEmail string `json:"raw_email"`
	}
	if err := jsonOrError(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if strings.TrimSpace(req.RawEmail) == "" {
		writeError(w, http.StatusBadRequest, "raw_email is required")
		return
	}

	// 1. Parse the email
	parsed := parseEmailText(req.RawEmail)

	// 2. Build annotated response
	resp := ProcessEmailResponse{
		Flights:  make([]AnnotatedFlight, 0, len(parsed.Flights)),
		Lodgings: make([]AnnotatedLodging, 0, len(parsed.Lodgings)),
	}

	// 3. Check each flight for duplicates
	for _, f := range parsed.Flights {
		af := AnnotatedFlight{ParsedFlight: f}
		dupReq := DupCheckRequest{
			Confirmation:  f.Confirmation,
			Airline:       f.Airline,
			FlightNo:      f.FlightNo,
			DepartAirport: f.DepartAirport,
			ArriveAirport: f.ArriveAirport,
			DepartTime:    f.DepartTime,
		}
		dupResp, err := checkDuplicate(dupReq)
		if err == nil && dupResp.IsDuplicate {
			af.IsDuplicate = true
			af.DuplicateOf = dupResp.Matches[0].TripName
		}
		resp.Flights = append(resp.Flights, af)
	}

	// 4. Check each lodging for duplicates
	for _, l := range parsed.Lodgings {
		al := AnnotatedLodging{ParsedLodging: l}
		dupReq := DupCheckRequest{
			Confirmation: l.Confirmation,
			HotelName:    l.HotelName,
			Checkin:      l.Checkin,
		}
		dupResp, err := checkDuplicate(dupReq)
		if err == nil && dupResp.IsDuplicate {
			al.IsDuplicate = true
			al.DuplicateOf = dupResp.Matches[0].TripName
		}
		resp.Lodgings = append(resp.Lodgings, al)
	}

	// 5. Check trip for duplicates
	if parsed.Trip != nil {
		at := &AnnotatedTrip{
			Destination: parsed.Trip.Destination,
			Start:       parsed.Trip.Start,
			End:         parsed.Trip.End,
		}
		dupReq := DupCheckRequest{
			Destination: parsed.Trip.Destination,
			Checkin:     parsed.Trip.Start,
		}
		dupResp, err := checkDuplicate(dupReq)
		if err == nil && dupResp.IsDuplicate {
			at.IsDuplicate = true
			at.DuplicateOf = dupResp.Matches[0].TripName
		}
		resp.Trip = at
	}

	writeJSON(w, http.StatusOK, resp)
}

// unused import guard
var _ = fmt.Sprintf
