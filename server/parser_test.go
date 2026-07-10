package main

import (
	"strings"
	"testing"
)

func TestParseEmailTextPrefersRealHotelReservation(t *testing.T) {
	text := `Hello ALEX,

View Account

Gold Member  #508639466

274,606 Points

Marty Hotel Bordeaux - Tapestry Collection by Hilton
153 rue Georges Bonnac, Bordeaux, 33000 FR

+33564376400

Your reservation for Sunday Sep 06, 2026 has been confirmed.

Confirmation # 3499106928

Sunday

Sep 06

Check In: 3:00 PM

5 Nights

Friday

Sep 11

Check Out: 11:00 AM

Your Room Summary:

Guest Name

ALEX EINEMER

Guests

2 Adults

Rooms

1

Room Plan

QUEEN GUEST ROOM

Rate Type

STANDARD ROOM REWARD

Your Rate Information

Honors Reward ID: 215474611

Sep-06-2026 - Sep-10-2026

60,000 Points Per Night

Sep-10-2026 - Sep-11-2026

5th standard reward free

Total price for Stay

240,000 Points Per Night

Tapestry Collection by Hilton See you soon, ALEX EINEMER
Hilton Honors membership and redemption of Points are subject to Hilton Honors Terms and Conditions.
hiltonhonors@hilton.com
`

	parsed := parseEmailText(text)
	if len(parsed.Lodgings) != 1 {
		t.Fatalf("expected exactly one lodging entry, got %d", len(parsed.Lodgings))
	}

	name := strings.ToLower(parsed.Lodgings[0].HotelName)
	if !strings.Contains(name, "marty hotel bordeaux") {
		t.Fatalf("expected real hotel name, got %q", parsed.Lodgings[0].HotelName)
	}
	if strings.Contains(name, "see you soon") || strings.Contains(name, "hiltonhonors") || strings.Contains(name, "@") {
		t.Fatalf("expected marketing/footer text to be ignored, got %q", parsed.Lodgings[0].HotelName)
	}
	if parsed.Lodgings[0].Address == "" {
		t.Fatalf("expected address to be captured from the reservation block, got empty")
	}
	if strings.Contains(strings.ToLower(parsed.Lodgings[0].Address), "cannot be answered") || strings.Contains(strings.ToLower(parsed.Lodgings[0].Address), "choose your room") || strings.Contains(strings.ToLower(parsed.Lodgings[0].Address), "hold") {
		t.Fatalf("expected address from reservation block, got %q", parsed.Lodgings[0].Address)
	}
	if parsed.Lodgings[0].Checkin == "" || parsed.Lodgings[0].Checkout == "" {
		t.Fatalf("expected check-in and check-out dates/times, got checkin=%q checkout=%q", parsed.Lodgings[0].Checkin, parsed.Lodgings[0].Checkout)
	}
}
