package domain

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalidMember  = errors.New("member id and name are required")
	ErrInvalidPlot    = errors.New("plot id, label, and positive max hours are required")
	ErrInvalidBooking = errors.New("member, plot, future date, and positive hours are required")
)

func ValidateMember(member Member) error {
	if strings.TrimSpace(member.ID) == "" || strings.TrimSpace(member.Name) == "" {
		return ErrInvalidMember
	}
	return nil
}

func ValidatePlot(plot Plot) error {
	if strings.TrimSpace(plot.ID) == "" || strings.TrimSpace(plot.Label) == "" || plot.MaxHours <= 0 {
		return ErrInvalidPlot
	}
	return nil
}

func ValidateBooking(memberID, plotID string, date time.Time, hours int) error {
	if strings.TrimSpace(memberID) == "" || strings.TrimSpace(plotID) == "" || hours <= 0 || date.IsZero() {
		return ErrInvalidBooking
	}
	return nil
}

func SameDay(left, right time.Time) bool {
	ly, lm, ld := left.Date()
	ry, rm, rd := right.Date()
	return ly == ry && lm == rm && ld == rd
}
