package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func initDB() error {
	schema := `
	CREATE TABLE IF NOT EXISTS trips (
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL DEFAULT '',
		start TEXT NOT NULL DEFAULT '',
		end TEXT NOT NULL DEFAULT '',
		destination TEXT NOT NULL DEFAULT ''
	);

	CREATE TABLE IF NOT EXISTS flights (
		id INTEGER PRIMARY KEY,
		trip_id INTEGER NOT NULL,
		airline TEXT NOT NULL DEFAULT '',
		flight_no TEXT NOT NULL DEFAULT '',
		depart_airport TEXT NOT NULL DEFAULT '',
		arrive_airport TEXT NOT NULL DEFAULT '',
		depart_time TEXT NOT NULL DEFAULT '',
		arrive_time TEXT NOT NULL DEFAULT '',
		confirmation TEXT NOT NULL DEFAULT '',
		FOREIGN KEY (trip_id) REFERENCES trips(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS lodgings (
		id INTEGER PRIMARY KEY,
		trip_id INTEGER NOT NULL,
		checkin TEXT NOT NULL DEFAULT '',
		checkout TEXT NOT NULL DEFAULT '',
		confirmation TEXT NOT NULL DEFAULT '',
		hotel_name TEXT NOT NULL DEFAULT '',
		address TEXT NOT NULL DEFAULT '',
		FOREIGN KEY (trip_id) REFERENCES trips(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS events (
		id INTEGER PRIMARY KEY,
		trip_id INTEGER NOT NULL,
		type TEXT NOT NULL DEFAULT '',
		start TEXT NOT NULL DEFAULT '',
		end TEXT NOT NULL DEFAULT '',
		name TEXT NOT NULL DEFAULT '',
		place_name TEXT NOT NULL DEFAULT '',
		address TEXT NOT NULL DEFAULT '',
		FOREIGN KEY (trip_id) REFERENCES trips(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS tours (
		id INTEGER PRIMARY KEY,
		trip_id INTEGER NOT NULL,
		type TEXT NOT NULL DEFAULT '',
		start TEXT NOT NULL DEFAULT '',
		end TEXT NOT NULL DEFAULT '',
		name TEXT NOT NULL DEFAULT '',
		confirmation TEXT NOT NULL DEFAULT '',
		start_location TEXT NOT NULL DEFAULT '',
		end_location TEXT NOT NULL DEFAULT '',
		FOREIGN KEY (trip_id) REFERENCES trips(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_flights_trip ON flights(trip_id);
	CREATE INDEX IF NOT EXISTS idx_lodgings_trip ON lodgings(trip_id);
	CREATE INDEX IF NOT EXISTS idx_events_trip ON events(trip_id);
	CREATE INDEX IF NOT EXISTS idx_tours_trip ON tours(trip_id);
	`
	_, err := db.Exec(schema)
	return err
}

type ImportData struct {
	Trips    []ImportTrip    `json:"trips"`
	Flights  []ImportFlight  `json:"flights"`
	Lodgings []ImportLodging `json:"lodgings"`
	Events   []ImportEvent   `json:"events"`
	Tours    []ImportTour    `json:"tours"`
}

type ImportTrip struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Start       string `json:"start"`
	End         string `json:"end"`
	Destination string `json:"destination"`
}

type ImportFlight struct {
	TripID        int64  `json:"tripId"`
	ID            int64  `json:"id"`
	Airline       string `json:"airline"`
	FlightNo      string `json:"flightNo"`
	DepartAirport string `json:"departAirport"`
	ArriveAirport string `json:"arriveAirport"`
	DepartTime    string `json:"departTime"`
	ArriveTime    string `json:"arriveTime"`
	Confirmation  string `json:"confirmation"`
}

type ImportLodging struct {
	TripID       int64  `json:"tripId"`
	ID           int64  `json:"id"`
	Checkin      string `json:"checkin"`
	Checkout     string `json:"checkout"`
	Confirmation string `json:"confirmation"`
	HotelName    string `json:"hotelName"`
	Address      string `json:"address"`
}

type ImportEvent struct {
	TripID    int64  `json:"tripId"`
	ID        int64  `json:"id"`
	Type      string `json:"type"`
	Start     string `json:"start"`
	End       string `json:"end"`
	Name      string `json:"name"`
	PlaceName string `json:"placeName"`
	Address   string `json:"address"`
}

type ImportTour struct {
	TripID        int64  `json:"tripId"`
	ID            int64  `json:"id"`
	Type          string `json:"type"`
	Start         string `json:"start"`
	End           string `json:"end"`
	Name          string `json:"name"`
	Confirmation  string `json:"confirmation"`
	StartLocation string `json:"startLocation"`
	EndLocation   string `json:"endLocation"`
}

func importData(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading data file: %w", err)
	}

	var imp ImportData
	if err := json.Unmarshal(data, &imp); err != nil {
		return fmt.Errorf("parsing data file: %w", err)
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Import trips
	stmt, err := tx.Prepare("INSERT OR IGNORE INTO trips (id, name, start, end, destination) VALUES (?, ?, ?, ?, ?)")
	if err != nil {
		return err
	}
	for _, t := range imp.Trips {
		_, err := stmt.Exec(t.ID, t.Name, t.Start, t.End, t.Destination)
		if err != nil {
			return fmt.Errorf("importing trip %d: %w", t.ID, err)
		}
	}
	stmt.Close()

	// Import flights
	stmt, err = tx.Prepare("INSERT OR IGNORE INTO flights (id, trip_id, airline, flight_no, depart_airport, arrive_airport, depart_time, arrive_time, confirmation) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)")
	if err != nil {
		return err
	}
	for _, f := range imp.Flights {
		_, err := stmt.Exec(f.ID, f.TripID, f.Airline, f.FlightNo, f.DepartAirport, f.ArriveAirport, f.DepartTime, f.ArriveTime, f.Confirmation)
		if err != nil {
			return fmt.Errorf("importing flight %d: %w", f.ID, err)
		}
	}
	stmt.Close()

	// Import lodgings
	stmt, err = tx.Prepare("INSERT OR IGNORE INTO lodgings (id, trip_id, checkin, checkout, confirmation, hotel_name, address) VALUES (?, ?, ?, ?, ?, ?, ?)")
	if err != nil {
		return err
	}
	for _, l := range imp.Lodgings {
		_, err := stmt.Exec(l.ID, l.TripID, l.Checkin, l.Checkout, l.Confirmation, l.HotelName, l.Address)
		if err != nil {
			return fmt.Errorf("importing lodging %d: %w", l.ID, err)
		}
	}
	stmt.Close()

	// Import events
	stmt, err = tx.Prepare("INSERT OR IGNORE INTO events (id, trip_id, type, start, end, name, place_name, address) VALUES (?, ?, ?, ?, ?, ?, ?, ?)")
	if err != nil {
		return err
	}
	for _, e := range imp.Events {
		_, err := stmt.Exec(e.ID, e.TripID, e.Type, e.Start, e.End, e.Name, e.PlaceName, e.Address)
		if err != nil {
			return fmt.Errorf("importing event %d: %w", e.ID, err)
		}
	}
	stmt.Close()

	// Import tours
	stmt, err = tx.Prepare("INSERT OR IGNORE INTO tours (id, trip_id, type, start, end, name, confirmation, start_location, end_location) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)")
	if err != nil {
		return err
	}
	for _, t := range imp.Tours {
		_, err := stmt.Exec(t.ID, t.TripID, t.Type, t.Start, t.End, t.Name, t.Confirmation, t.StartLocation, t.EndLocation)
		if err != nil {
			return fmt.Errorf("importing tour %d: %w", t.ID, err)
		}
	}
	stmt.Close()

	return tx.Commit()
}
