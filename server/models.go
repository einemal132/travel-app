package main

// API models - JSON field names match the original data.json format for frontend compatibility

type Trip struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Start       string    `json:"start"`
	End         string    `json:"end"`
	Destination string    `json:"destination"`
	Flights     []Flight  `json:"flights,omitempty"`
	Lodgings    []Lodging `json:"lodgings,omitempty"`
	Events      []Event   `json:"events,omitempty"`
	Tours       []Tour    `json:"tours,omitempty"`
}

type TripInput struct {
	Name        string `json:"name"`
	Start       string `json:"start"`
	End         string `json:"end"`
	Destination string `json:"destination"`
}

type Flight struct {
	ID            int64  `json:"id"`
	TripID        int64  `json:"tripId"`
	Airline       string `json:"airline"`
	FlightNo      string `json:"flightNo"`
	DepartAirport string `json:"departAirport"`
	ArriveAirport string `json:"arriveAirport"`
	DepartTime    string `json:"departTime"`
	ArriveTime    string `json:"arriveTime"`
	Confirmation  string `json:"confirmation"`
}

type FlightInput struct {
	Airline       string `json:"airline"`
	FlightNo      string `json:"flightNo"`
	DepartAirport string `json:"departAirport"`
	ArriveAirport string `json:"arriveAirport"`
	DepartTime    string `json:"departTime"`
	ArriveTime    string `json:"arriveTime"`
	Confirmation  string `json:"confirmation"`
}

type Lodging struct {
	ID           int64  `json:"id"`
	TripID       int64  `json:"tripId"`
	Checkin      string `json:"checkin"`
	Checkout     string `json:"checkout"`
	Confirmation string `json:"confirmation"`
	HotelName    string `json:"hotelName"`
	Address      string `json:"address"`
}

type LodgingInput struct {
	Checkin      string `json:"checkin"`
	Checkout     string `json:"checkout"`
	Confirmation string `json:"confirmation"`
	HotelName    string `json:"hotelName"`
	Address      string `json:"address"`
}

type Event struct {
	ID        int64  `json:"id"`
	TripID    int64  `json:"tripId"`
	Type      string `json:"type"`
	Start     string `json:"start"`
	End       string `json:"end"`
	Name      string `json:"name"`
	PlaceName string `json:"placeName"`
	Address   string `json:"address"`
}

type EventInput struct {
	Type      string `json:"type"`
	Start     string `json:"start"`
	End       string `json:"end"`
	Name      string `json:"name"`
	PlaceName string `json:"placeName"`
	Address   string `json:"address"`
}

type Tour struct {
	ID            int64  `json:"id"`
	TripID        int64  `json:"tripId"`
	Type          string `json:"type"`
	Start         string `json:"start"`
	End           string `json:"end"`
	Name          string `json:"name"`
	Confirmation  string `json:"confirmation"`
	StartLocation string `json:"startLocation"`
	EndLocation   string `json:"endLocation"`
}

type TourInput struct {
	Type          string `json:"type"`
	Start         string `json:"start"`
	End           string `json:"end"`
	Name          string `json:"name"`
	Confirmation  string `json:"confirmation"`
	StartLocation string `json:"startLocation"`
	EndLocation   string `json:"endLocation"`
}

type Stats struct {
	TotalTrips     int            `json:"totalTrips"`
	TotalFlights   int            `json:"totalFlights"`
	TotalLodgings  int            `json:"totalLodgings"`
	TotalEvents    int            `json:"totalEvents"`
	TotalTours     int            `json:"totalTours"`
	Airlines       map[string]int `json:"airlines"`
	Destinations   map[string]int `json:"destinations"`
	TripsByYear    map[string]int `json:"tripsByYear"`
	FlightsByYear  map[string]int `json:"flightsByYear"`
	UniqueAirports []string       `json:"uniqueAirports"`
}
