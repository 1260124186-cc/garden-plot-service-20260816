package domain

import "time"

type Member struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Plot struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	MaxHours int    `json:"max_hours"`
}

type BookingStatus string

const (
	BookingScheduled BookingStatus = "scheduled"
	BookingCheckedIn BookingStatus = "checked_in"
	BookingCanceled  BookingStatus = "canceled"
)

type Booking struct {
	ID       string        `json:"id"`
	MemberID string        `json:"member_id"`
	PlotID   string        `json:"plot_id"`
	Date     time.Time     `json:"date"`
	Hours    int           `json:"hours"`
	Status   BookingStatus `json:"status"`
}

type UsageReport struct {
	From          time.Time `json:"from"`
	To            time.Time `json:"to"`
	Scheduled     int       `json:"scheduled"`
	CheckedIn     int       `json:"checked_in"`
	Canceled      int       `json:"canceled"`
	ReservedHours int       `json:"reserved_hours"`
}
