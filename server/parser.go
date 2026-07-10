package main

import (
	"regexp"
	"strings"
)

// ParsedEmail contains structured travel data extracted from raw email text
type ParsedEmail struct {
	Flights  []ParsedFlight  `json:"flights"`
	Lodgings []ParsedLodging `json:"lodgings"`
	Trip     *ParsedTrip     `json:"trip,omitempty"`
}

type ParsedFlight struct {
	Airline       string `json:"airline"`
	FlightNo      string `json:"flightNo"`
	DepartAirport string `json:"departAirport"`
	ArriveAirport string `json:"arriveAirport"`
	DepartTime    string `json:"departTime"`
	ArriveTime    string `json:"arriveTime"`
	Confirmation  string `json:"confirmation"`
}

type ParsedLodging struct {
	HotelName    string `json:"hotelName"`
	Address      string `json:"address"`
	Checkin      string `json:"checkin"`
	Checkout     string `json:"checkout"`
	Confirmation string `json:"confirmation"`
}

type ParsedTrip struct {
	Destination string `json:"destination"`
	Start       string `json:"start"`
	End         string `json:"end"`
}

// Airline code to name mapping for common carriers
var airlineCodes = map[string]string{
	"AA": "American Airlines", "UA": "United Airlines", "DL": "Delta Air Lines",
	"WN": "Southwest Airlines", "B6": "JetBlue", "AS": "Alaska Airlines",
	"NK": "Spirit Airlines", "F9": "Frontier Airlines", "G4": "Allegiant Air",
	"HA": "Hawaiian Airlines", "SY": "Sun Country", "BA": "British Airways",
	"LH": "Lufthansa", "AF": "Air France", "KL": "KLM", "EK": "Emirates",
	"QR": "Qatar Airways", "SQ": "Singapore Airlines", "CX": "Cathay Pacific",
	"AC": "Air Canada", "QF": "Qantas", "VS": "Virgin Atlantic",
	"TK": "Turkish Airlines", "LX": "Swiss", "OS": "Austrian",
	"IB": "Iberia", "AZ": "ITA Airways", "SK": "SAS",
}

// Common airport codes for validation
var knownAirports = map[string]bool{
	"JFK": true, "LAX": true, "ORD": true, "ATL": true, "DFW": true,
	"DEN": true, "SFO": true, "SEA": true, "LAS": true, "MCO": true,
	"EWR": true, "BOS": true, "MSP": true, "DTW": true, "PHL": true,
	"CLT": true, "MIA": true, "IAH": true, "PHX": true, "SLC": true,
	"IAD": true, "DCA": true, "FLL": true, "TPA": true, "SAN": true,
	"BWI": true, "STL": true, "HNL": true, "OAK": true, "SJC": true,
	"AUS": true, "BNA": true, "RDU": true, "MCI": true, "CLE": true,
	"SMF": true, "IND": true, "PIT": true, "CMH": true, "SAT": true,
	"PDX": true, "MKE": true, "RSW": true, "SNA": true, "DAL": true,
	"HOU": true, "MDW": true, "BUR": true, "LGA": true, "ABQ": true,
	"LHR": true, "CDG": true, "FRA": true, "AMS": true, "FCO": true,
	"MAD": true, "BCN": true, "MUC": true, "ZRH": true, "IST": true,
	"DXB": true, "NRT": true, "HND": true, "SIN": true, "HKG": true,
	"ICN": true, "BKK": true, "SYD": true, "MEL": true, "YYZ": true,
	"YVR": true, "CUN": true, "MEX": true, "GRU": true, "BOG": true,
}

var (
	// Flight patterns
	// "UA 872", "UA872", "United 872", "Flight UA872"
	reFlightCode = regexp.MustCompile(`(?i)(?:flight\s+)?([A-Z]{2})\s*(\d{1,4})\b`)
	// "EWR to MCO", "EWR → MCO", "EWR - MCO", "from EWR to MCO"
	reAirportRoute = regexp.MustCompile(`(?i)(?:from\s+)?([A-Z]{3})\s*(?:to|→|->|-)\s*([A-Z]{3})`)
	// Depart/Arrive times: "Departs: 8:32 AM", "Departure: 2024-10-21 08:32"
	reDepartTime = regexp.MustCompile(`(?i)(?:depart(?:s|ure|ing)?|dep\.?)\s*:?\s*(.{5,30})`)
	reArriveTime = regexp.MustCompile(`(?i)(?:arriv(?:e|es|al|ing)?|arr\.?)\s*:?\s*(.{5,30})`)
	// Confirmation codes (6-char alphanumeric, typical airline confirmation)
	reConfirmation = regexp.MustCompile(`(?i)(?:confirm(?:ation)?|booking|record\s+locator|pnr|reference)\s*(?:number|code|#|no\.?)?\s*:?\s*([A-Z0-9]{5,8})`)
	// Generic 6-char confirmation
	reConfCode6 = regexp.MustCompile(`\b([A-Z]{1}[A-Z0-9]{5})\b`)

	// Hotel patterns
	reHotelName        = regexp.MustCompile(`(?i)\b(?:[A-Za-z0-9&.'’+-]+(?: [A-Za-z0-9&.'’+-]+){0,2} )?(?:hotel|inn|suites?|resort|lodge|motel|residence|marriott|hilton|hyatt|sheraton|westin|courtyard|hampton|holiday\s+inn|best\s+western|comfort\s+(?:inn|suites)|fairfield|springhill|towneplace|homewood|embassy|doubletree|radisson|wyndham|la\s+quinta|days\s+inn|ramada|super\s+8|quality\s+inn|clarion|cambria|ascend)\s*[^\n]{0,80}`)
	reCheckin          = regexp.MustCompile(`(?i)check[- ]?in\s*:?[\s\xA0]*([^\n]{1,60})`)
	reCheckout         = regexp.MustCompile(`(?i)check[- ]?out\s*:?[\s\xA0]*([^\n]{1,60})`)
	reHotelConf        = regexp.MustCompile(`(?i)(?:confirm(?:ation)?|booking|reservation)\s*(?:number|code|#|no\.?)?\s*:?[\s\xA0]*([A-Z0-9]{4,15})`)
	reAddress          = regexp.MustCompile(`(?i)(?:address|location|located\s+at)\s*:?[\s\xA0]*([^\n]{10,120})`)
	reHotelAddressLine = regexp.MustCompile(`(?i)^\s*\d{1,4}\s+[^\n,]{5,80},\s*[A-Za-zÀ-ÿ .'-]{2,30},\s*\d{2,6}\b`)
	reDateWeekday      = regexp.MustCompile(`(?i)^(?:Sunday|Monday|Tuesday|Wednesday|Thursday|Friday|Saturday)\b`)
	reDateMonthDay     = regexp.MustCompile(`(?i)^(?:Jan(?:uary)?|Feb(?:ruary)?|Mar(?:ch)?|Apr(?:il)?|May|Jun(?:e)?|Jul(?:y)?|Aug(?:ust)?|Sep(?:tember)?|Oct(?:ober)?|Nov(?:ember)?|Dec(?:ember)?)\s+\d{1,2}(?:,?\s*\d{4})?$`)
	reHyphenDate       = regexp.MustCompile(`(?i)\b(?:Jan(?:uary)?|Feb(?:ruary)?|Mar(?:ch)?|Apr(?:il)?|May|Jun(?:e)?|Jul(?:y)?|Aug(?:ust)?|Sep(?:tember)?|Oct(?:ober)?|Nov(?:ember)?|Dec(?:ember)?)-\d{2}-\d{4}\b`)
	reHyphenDateRange  = regexp.MustCompile(`(?i)\b((?:Jan(?:uary)?|Feb(?:ruary)?|Mar(?:ch)?|Apr(?:il)?|May|Jun(?:e)?|Jul(?:y)?|Aug(?:ust)?|Sep(?:tember)?|Oct(?:ober)?|Nov(?:ember)?|Dec(?:ember)?)-\d{2}-\d{4})\s*(?:–|-|to|through)\s*((?:Jan(?:uary)?|Feb(?:ruary)?|Mar(?:ch)?|Apr(?:il)?|May|Jun(?:e)?|Jul(?:y)?|Aug(?:ust)?|Sep(?:tember)?|Oct(?:ober)?|Nov(?:ember)?|Dec(?:ember)?)-\d{2}-\d{4})\b`)

	// Date patterns
	reDateRange  = regexp.MustCompile(`(?i)(\w+\s+\d{1,2})\s*(?:–|-|to|through)\s*(\w+\s+\d{1,2})(?:,?\s*(\d{4}))?`)
	reSingleDate = regexp.MustCompile(`(?i)((?:Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)\w*\s+\d{1,2}(?:,?\s*\d{4})?)`)
	reISODate    = regexp.MustCompile(`(\d{4}-\d{2}-\d{2}(?:[T ]\d{2}:\d{2}(?::\d{2})?)?)`)

	// Destination / location
	reDestination = regexp.MustCompile(`(?i)(?:destination|traveling\s+to|trip\s+to|headed\s+to|visiting)\s*:?\s*([^\n]{3,50})`)
)

func parseEmailText(text string) ParsedEmail {
	result := ParsedEmail{
		Flights:  []ParsedFlight{},
		Lodgings: []ParsedLodging{},
	}

	lines := strings.Split(text, "\n")
	upperText := strings.ToUpper(text)

	// === Parse Flights ===
	var flights []ParsedFlight

	// Find flight codes
	flightMatches := reFlightCode.FindAllStringSubmatch(text, -1)
	for _, m := range flightMatches {
		airlineCode := strings.ToUpper(m[1])
		flightNum := m[2]
		// Validate it looks like a real airline code
		if _, ok := airlineCodes[airlineCode]; ok {
			f := ParsedFlight{
				Airline:  airlineCode,
				FlightNo: flightNum,
			}
			// Deduplicate
			dupe := false
			for _, existing := range flights {
				if existing.Airline == f.Airline && existing.FlightNo == f.FlightNo {
					dupe = true
					break
				}
			}
			if !dupe {
				flights = append(flights, f)
			}
		}
	}

	// Find airport routes
	routeMatches := reAirportRoute.FindAllStringSubmatch(upperText, -1)
	var routes [][2]string
	for _, m := range routeMatches {
		from := m[1]
		to := m[2]
		if knownAirports[from] && knownAirports[to] {
			routes = append(routes, [2]string{from, to})
		}
	}

	// Match routes to flights
	for i := range flights {
		if i < len(routes) {
			flights[i].DepartAirport = routes[i][0]
			flights[i].ArriveAirport = routes[i][1]
		}
	}

	// If we found routes but no flights, create entries from routes
	if len(flights) == 0 && len(routes) > 0 {
		for _, r := range routes {
			flights = append(flights, ParsedFlight{
				DepartAirport: r[0],
				ArriveAirport: r[1],
			})
		}
	}

	// Find departure/arrival times
	depMatches := reDepartTime.FindAllStringSubmatch(text, -1)
	arrMatches := reArriveTime.FindAllStringSubmatch(text, -1)
	for i := range flights {
		if i < len(depMatches) {
			flights[i].DepartTime = cleanDateStr(depMatches[i][1])
		}
		if i < len(arrMatches) {
			flights[i].ArriveTime = cleanDateStr(arrMatches[i][1])
		}
	}

	// Find confirmation codes
	confMatches := reConfirmation.FindAllStringSubmatch(text, -1)
	var confCodes []string
	for _, m := range confMatches {
		confCodes = append(confCodes, m[1])
	}

	// Try 6-char codes if no explicit confirmations found
	if len(confCodes) == 0 {
		for _, m := range reConfCode6.FindAllStringSubmatch(text, -1) {
			code := m[1]
			// Filter out common non-confirmation words
			if !isCommonWord(code) && len(code) == 6 {
				confCodes = append(confCodes, code)
			}
		}
	}

	// Assign first confirmation to flights if near flight context
	confIdx := 0
	for i := range flights {
		if confIdx < len(confCodes) {
			flights[i].Confirmation = confCodes[confIdx]
			confIdx++
		}
	}

	result.Flights = flights

	// === Parse Hotels/Lodgings ===
	var lodgings []ParsedLodging

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if m := reHotelName.FindString(trimmed); m != "" {
			name := cleanHotelName(strings.TrimSpace(m))
			if name == "" || !isLikelyHotelNameCandidate(trimmed, lines, i) {
				continue
			}
			l := ParsedLodging{HotelName: name}
			dupe := false
			for _, existing := range lodgings {
				if strings.EqualFold(existing.HotelName, l.HotelName) {
					dupe = true
					break
				}
			}
			if !dupe {
				lodgings = append(lodgings, l)
			}
		}
	}

	// Build lodging line indexes so check-in/out values attach to the nearest preceding lodging.
	lodgingLines := make([]int, len(lodgings))
	for idx := range lodgingLines {
		lodgingLines[idx] = -1
	}
	for i, line := range lines {
		for idx, lodging := range lodgings {
			if lodgingLines[idx] == -1 && strings.Contains(strings.ToLower(line), strings.ToLower(lodging.HotelName)) {
				lodgingLines[idx] = i
			}
		}
	}
	findLodgingForLine := func(lineIdx int) int {
		bestIdx, bestLine := -1, -1
		for idx, lineNum := range lodgingLines {
			if lineNum >= 0 && lineNum <= lineIdx && lineNum > bestLine {
				bestIdx = idx
				bestLine = lineNum
			}
		}
		return bestIdx
	}

	// Find stay date lines such as "Sunday Sep 06" and associate them with check-in/check-out lines.
	stayDateLines := make(map[int]string)
	for i, line := range lines {
		if m := reDateWeekday.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			if nextIdx := i + 1; nextIdx < len(lines) {
				maybeDate := strings.TrimSpace(lines[nextIdx])
				if reDateMonthDay.MatchString(maybeDate) {
					stayDateLines[i] = enrichDateWithYear(cleanDateStr(maybeDate), text)
				}
			}
		}
	}

	findStayDate := func(lineIdx int) string {
		for j := lineIdx - 1; j >= 0 && j >= lineIdx-6; j-- {
			if reDateWeekday.MatchString(strings.TrimSpace(lines[j])) {
				for offset := 1; offset <= 4 && j+offset < len(lines); offset++ {
					maybeDate := strings.TrimSpace(lines[j+offset])
					if maybeDate == "" {
						continue
					}
					if reDateMonthDay.MatchString(maybeDate) {
						return enrichDateWithYear(cleanDateStr(maybeDate), text)
					}
				}
			}
		}
		return ""
	}

	for i, line := range lines {
		trimmedLine := strings.TrimSpace(line)
		if m := reCheckin.FindStringSubmatch(trimmedLine); m != nil {
			if isLikelyCheckInLine(trimmedLine, lines, i) {
				checkInTime := cleanDateStr(m[1])
				if checkInDate := findStayDate(i); checkInDate != "" {
					checkInTime = checkInDate + " " + checkInTime
				}
				if idx := findLodgingForLine(i); idx != -1 {
					lodgings[idx].Checkin = checkInTime
				} else if len(lodgings) > 0 {
					lodgings[0].Checkin = checkInTime
				}
			}
		}
		if m := reCheckout.FindStringSubmatch(trimmedLine); m != nil {
			if isLikelyCheckOutLine(trimmedLine, lines, i) {
				checkOutTime := cleanDateStr(m[1])
				if checkOutDate := findStayDate(i); checkOutDate != "" {
					checkOutTime = checkOutDate + " " + checkOutTime
				}
				if idx := findLodgingForLine(i); idx != -1 {
					lodgings[idx].Checkout = checkOutTime
				} else if len(lodgings) > 0 {
					lodgings[0].Checkout = checkOutTime
				}
			}
		}
	}

	// Find hotel confirmations - look for confirmations that appear near hotel context
	hotelConfMatches := reHotelConf.FindAllStringSubmatch(text, -1)
	// Build set of codes already used by flights
	flightConfSet := make(map[string]bool)
	for _, f := range flights {
		if f.Confirmation != "" {
			flightConfSet[f.Confirmation] = true
		}
	}
	// Filter hotel confs to exclude flight confs
	var hotelConfs []string
	for _, m := range hotelConfMatches {
		if !flightConfSet[m[1]] {
			hotelConfs = append(hotelConfs, m[1])
		}
	}
	for i := range lodgings {
		if i < len(hotelConfs) {
			lodgings[i].Confirmation = hotelConfs[i]
		}
	}

	// Find address
	addrMatches := reAddress.FindAllStringSubmatch(text, -1)
	for i := range lodgings {
		if i < len(addrMatches) {
			lodgings[i].Address = strings.TrimSpace(addrMatches[i][1])
		}
	}

	// If address is not explicitly labeled, try the line immediately after the hotel name.
	for i, lodging := range lodgings {
		if lodging.Address != "" {
			continue
		}
		for j, line := range lines {
			if strings.Contains(strings.ToLower(line), strings.ToLower(lodging.HotelName)) {
				for k := j + 1; k <= j+2 && k < len(lines); k++ {
					if addr := extractAddressLine(lines[k]); addr != "" {
						lodgings[i].Address = addr
						break
					}
				}
				if lodgings[i].Address != "" {
					break
				}
			}
		}
	}

	result.Lodgings = lodgings

	// === Parse Trip Info ===
	destMatches := reDestination.FindAllStringSubmatch(text, -1)
	if len(destMatches) > 0 {
		trip := &ParsedTrip{
			Destination: strings.TrimSpace(destMatches[0][1]),
		}
		result.Trip = trip
	}

	// Find date ranges for trip
	dateRangeMatches := reDateRange.FindAllStringSubmatch(text, -1)
	if len(dateRangeMatches) > 0 {
		if result.Trip == nil {
			result.Trip = &ParsedTrip{}
		}
		start := dateRangeMatches[0][1]
		end := dateRangeMatches[0][2]
		yr := dateRangeMatches[0][3]
		if yr != "" {
			start += ", " + yr
			if !strings.Contains(end, yr) {
				end += ", " + yr
			}
		}
		result.Trip.Start = strings.TrimSpace(start)
		result.Trip.End = strings.TrimSpace(end)
	}

	// Also try ISO dates
	isoMatches := reISODate.FindAllStringSubmatch(text, -1)
	if len(isoMatches) >= 2 {
		if result.Trip == nil {
			result.Trip = &ParsedTrip{}
		}
		if result.Trip.Start == "" {
			result.Trip.Start = isoMatches[0][1]
		}
		if result.Trip.End == "" {
			result.Trip.End = isoMatches[len(isoMatches)-1][1]
		}
	}

	// Fallback: parse date ranges with alternative hotel reservation formatting.
	if result.Trip != nil && result.Trip.Start == "" && result.Trip.End == "" {
		if m := reDateRange.FindStringSubmatch(text); m != nil {
			if result.Trip == nil {
				result.Trip = &ParsedTrip{}
			}
			result.Trip.Start = cleanDateStr(m[1])
			result.Trip.End = cleanDateStr(m[2])
		}
	}

	// Try to extract destination from context if not found
	if result.Trip != nil && result.Trip.Destination == "" {
		// Try to get destination from lodging address or flight arrival
		if len(result.Lodgings) > 0 && result.Lodgings[0].Address != "" {
			result.Trip.Destination = result.Lodgings[0].Address
		}
	}

	// Look for destination in subject line patterns
	for _, line := range lines {
		line = strings.TrimSpace(line)
		low := strings.ToLower(line)
		if strings.HasPrefix(low, "subject:") {
			subj := strings.TrimPrefix(line, "Subject:")
			subj = strings.TrimPrefix(subj, "subject:")
			subj = strings.TrimSpace(subj)
			if result.Trip == nil && subj != "" {
				result.Trip = &ParsedTrip{}
			}
			if result.Trip != nil && result.Trip.Destination == "" {
				// Try to extract city from subject
				for _, kw := range []string{"trip to ", "travel to ", "booking in ", "reservation in ", "flight to "} {
					if idx := strings.Index(strings.ToLower(subj), kw); idx != -1 {
						dest := strings.TrimSpace(subj[idx+len(kw):])
						if dest != "" {
							result.Trip.Destination = dest
						}
						break
					}
				}
			}
			break
		}
	}

	return result
}

func cleanDateStr(s string) string {
	s = strings.TrimSpace(s)
	// Try to find an ISO date within the string
	if m := reISODate.FindString(s); m != "" {
		return m
	}
	// Try to find a hyphen-delimited date such as Sep-06-2026
	if m := reHyphenDate.FindString(s); m != "" {
		return strings.ReplaceAll(m, "-", " ")
	}
	// Try to find a human-readable date
	if m := reSingleDate.FindString(s); m != "" {
		return m
	}
	// Return the raw string trimmed
	// Cut at newline, comma, pipe
	for _, sep := range []string{"\n", "|", "\t"} {
		if idx := strings.Index(s, sep); idx > 0 {
			s = s[:idx]
		}
	}
	return strings.TrimSpace(s)
}

func extractAddressLine(line string) string {
	line = strings.TrimSpace(line)
	if reHotelAddressLine.MatchString(line) {
		return line
	}
	return ""
}

func cleanHotelName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.TrimRight(name, ".,;:!")
	lower := strings.ToLower(name)
	if idx := strings.Index(lower, " confirmed"); idx != -1 {
		name = strings.TrimSpace(name[:idx])
	}
	if idx := strings.Index(lower, " under confirmation"); idx != -1 {
		name = strings.TrimSpace(name[:idx])
	}
	for _, prefix := range []string{"Hotel:", "Hotel -", "hotel:", "hotel -"} {
		if strings.HasPrefix(name, prefix) {
			name = strings.TrimSpace(strings.TrimPrefix(name, prefix))
			break
		}
	}
	if idx := strings.Index(name, ":"); idx != -1 {
		prefix := strings.TrimSpace(name[:idx])
		if isHotelKeyword(strings.ToLower(prefix)) {
			name = prefix
		}
	}
	return strings.TrimSpace(name)
}

func isLikelyHotelNameCandidate(line string, lines []string, idx int) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || len(trimmed) < 4 {
		return false
	}
	lower := strings.ToLower(trimmed)
	for _, blocked := range []string{
		"unsubscribe", "marketing communications", "opt in", "offers", "discounts",
		"updates", "trademark", "customer care", "customer service", "monthly statement",
		"see you soon", "directly", "choose your room", "smoke-free", "incidentals",
		"room summary", "guest name", "full anticipated", "terms and", "points per night",
		"total price", "for the stay", "@", "email", "communications", "booking directly",
	} {
		if strings.Contains(lower, blocked) {
			return false
		}
	}
	if strings.Contains(lower, "was canceled") || strings.Contains(lower, "canceled") || strings.Contains(lower, "cancelled") || strings.Contains(lower, "cancellation") {
		return false
	}
	if strings.Contains(lower, "www.") || strings.Contains(lower, "http") || strings.Contains(lower, ".com") {
		return false
	}
	words := strings.Fields(trimmed)
	if len(words) <= 1 {
		return false
	}
	if !isHotelKeyword(lower) {
		return false
	}
	for j := idx - 6; j <= idx+6 && j < len(lines); j++ {
		if j < 0 {
			continue
		}
		ctx := strings.ToLower(strings.TrimSpace(lines[j]))
		if strings.Contains(ctx, "reservation") || strings.Contains(ctx, "confirmed") || strings.Contains(ctx, "confirmation") || strings.Contains(ctx, "check in") || strings.Contains(ctx, "check out") || strings.Contains(ctx, "room") || strings.Contains(ctx, "stay") || strings.Contains(ctx, "address") || strings.Contains(ctx, "guest") || strings.Contains(ctx, "rate") || strings.Contains(ctx, "points") {
			return true
		}
	}
	return false
}

func isHotelKeyword(lower string) bool {
	for _, keyword := range []string{"hotel", "inn", "resort", "lodge", "motel", "residence", "marriott", "hyatt", "sheraton", "westin", "courtyard", "hampton", "embassy", "doubletree", "radisson", "wyndham", "quinta", "ramada", "clarion", "cambria", "ascend"} {
		if strings.Contains(lower, keyword) {
			return true
		}
	}
	return false
}

func isLikelyCheckInLine(line string, lines []string, idx int) bool {
	lower := strings.ToLower(strings.TrimSpace(line))
	if strings.Contains(lower, "choose your room") || strings.Contains(lower, "hold may") || strings.Contains(lower, "incidentals") || strings.Contains(lower, "full anticipated") {
		return false
	}
	for j := idx - 3; j <= idx+3 && j < len(lines); j++ {
		if j < 0 {
			continue
		}
		ctx := strings.ToLower(strings.TrimSpace(lines[j]))
		if strings.Contains(ctx, "reservation") || strings.Contains(ctx, "confirmed") || strings.Contains(ctx, "confirmation") || strings.Contains(ctx, "room") || strings.Contains(ctx, "stay") || strings.Contains(ctx, "guest") || strings.Contains(ctx, "rate") || strings.Contains(ctx, "nights") {
			return true
		}
	}
	return false
}

func isLikelyCheckOutLine(line string, lines []string, idx int) bool {
	lower := strings.ToLower(strings.TrimSpace(line))
	if strings.Contains(lower, "choose your room") || strings.Contains(lower, "hold may") || strings.Contains(lower, "incidentals") || strings.Contains(lower, "full anticipated") {
		return false
	}
	for j := idx - 3; j <= idx+3 && j < len(lines); j++ {
		if j < 0 {
			continue
		}
		ctx := strings.ToLower(strings.TrimSpace(lines[j]))
		if strings.Contains(ctx, "reservation") || strings.Contains(ctx, "confirmed") || strings.Contains(ctx, "confirmation") || strings.Contains(ctx, "room") || strings.Contains(ctx, "stay") || strings.Contains(ctx, "guest") || strings.Contains(ctx, "rate") || strings.Contains(ctx, "nights") {
			return true
		}
	}
	return false
}

func enrichDateWithYear(date, context string) string {
	date = strings.TrimSpace(date)
	if strings.Contains(date, ",") || strings.Contains(date, "20") {
		return date
	}
	if date == "" {
		return date
	}
	pattern := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(date) + `(?:,?\s*\d{4})\b`)
	if m := pattern.FindString(context); m != "" {
		return strings.TrimSpace(m)
	}
	hyphen := strings.ReplaceAll(date, " ", "-")
	pattern = regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(hyphen) + `\b`)
	if m := pattern.FindString(context); m != "" {
		return strings.TrimSpace(strings.ReplaceAll(m, "-", " "))
	}
	return date
}

func isCommonWord(s string) bool {
	common := map[string]bool{
		"FLIGHT": true, "HOTEL": true, "CHECK": true, "TOTAL": true,
		"PRICE": true, "GUEST": true, "PHONE": true, "EMAIL": true,
		"TRAVEL": true, "BOARD": true, "CLASS": true, "ADULT": true,
		"CHILD": true, "NIGHT": true, "SUITE": true, "DELUX": true,
	}
	return common[strings.ToUpper(s)]
}
