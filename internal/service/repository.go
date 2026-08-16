package service

import (
	"context"
	"time"

	"github.com/1260124186-cc/garden-plot-service-20260816/internal/domain"
)

type Repository interface {
	SaveMember(ctx context.Context, member domain.Member) error
	FindMember(ctx context.Context, id string) (domain.Member, bool, error)
	SavePlot(ctx context.Context, plot domain.Plot) error
	FindPlot(ctx context.Context, id string) (*domain.Plot, bool, error)
	SaveBooking(ctx context.Context, booking domain.Booking) error
	FindBooking(ctx context.Context, id string) (domain.Booking, bool, error)
	ListBookings(ctx context.Context, from, to time.Time) ([]domain.Booking, error)
	UpdateBooking(ctx context.Context, booking domain.Booking) error
}
