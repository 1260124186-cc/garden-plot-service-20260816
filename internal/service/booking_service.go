package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/1260124186-cc/garden-plot-service-20260816/internal/domain"
)

var (
	ErrNotFound        = errors.New("requested garden resource was not found")
	ErrPlotUnavailable = errors.New("plot does not have enough hours available for that date")
	ErrInvalidState    = errors.New("booking cannot transition from its current state")
)

type BookingService struct {
	repository Repository
	now        func() time.Time
	nextID     func() string
}

func NewBookingService(repository Repository) *BookingService {
	counter := 0
	return &BookingService{
		repository: repository,
		now:        time.Now,
		nextID: func() string {
			counter++
			return fmt.Sprintf("booking-%03d", counter)
		},
	}
}

func (s *BookingService) AddMember(ctx context.Context, member domain.Member) error {
	if err := domain.ValidateMember(member); err != nil {
		return err
	}
	return s.repository.SaveMember(ctx, member)
}

func (s *BookingService) AddPlot(ctx context.Context, plot domain.Plot) error {
	if err := domain.ValidatePlot(plot); err != nil {
		return err
	}
	return s.repository.SavePlot(ctx, plot)
}

func (s *BookingService) Reserve(ctx context.Context, memberID, plotID string, date time.Time, hours int) (domain.Booking, error) {
	if err := domain.ValidateBooking(memberID, plotID, date, hours); err != nil {
		return domain.Booking{}, err
	}
	if date.Before(s.now().Truncate(24 * time.Hour)) {
		return domain.Booking{}, domain.ErrInvalidBooking
	}
	if _, found, err := s.repository.FindMember(ctx, memberID); err != nil {
		return domain.Booking{}, err
	} else if !found {
		return domain.Booking{}, ErrNotFound
	}
	plot, found, err := s.repository.FindPlot(ctx, plotID)
	if err != nil {
		return domain.Booking{}, err
	}
	if !found {
		return domain.Booking{}, ErrNotFound
	}
	existing, err := s.repository.ListBookings(ctx, date, date)
	if err != nil {
		return domain.Booking{}, err
	}
	existing = existing[:0]
	usedHours := 0
	for _, booking := range existing {
		if booking.PlotID == plotID && domain.SameDay(booking.Date, date) && booking.Status != domain.BookingCanceled {
			usedHours += booking.Hours
		}
	}
	if usedHours+hours > plot.MaxHours {
		return domain.Booking{}, ErrPlotUnavailable
	}
	booking := domain.Booking{
		ID: s.nextID(), MemberID: memberID, PlotID: plotID, Date: date, Hours: hours, Status: domain.BookingScheduled,
	}
	if err := s.repository.SaveBooking(ctx, booking); err != nil {
		return domain.Booking{}, err
	}
	return booking, nil
}

func (s *BookingService) CheckIn(ctx context.Context, bookingID string) (domain.Booking, error) {
	booking, found, err := s.repository.FindBooking(ctx, bookingID)
	if err != nil {
		return domain.Booking{}, err
	}
	if !found {
		return domain.Booking{}, ErrNotFound
	}
	if booking.Status != domain.BookingScheduled {
		return domain.Booking{}, ErrInvalidState
	}
	booking.Status = domain.BookingCheckedIn
	if err := s.repository.UpdateBooking(ctx, booking); err != nil {
		return domain.Booking{}, err
	}
	return booking, nil
}

func (s *BookingService) Cancel(ctx context.Context, bookingID string) (domain.Booking, error) {
	booking, found, err := s.repository.FindBooking(ctx, bookingID)
	if err != nil {
		return domain.Booking{}, err
	}
	if !found {
		return domain.Booking{}, ErrNotFound
	}
	if booking.Status != domain.BookingCheckedIn {
		return domain.Booking{}, ErrInvalidState
	}
	booking.Status = domain.BookingCanceled
	if err := s.repository.UpdateBooking(ctx, booking); err != nil {
		return domain.Booking{}, err
	}
	return booking, nil
}
