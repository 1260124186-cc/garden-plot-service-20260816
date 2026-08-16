package store

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/1260124186-cc/garden-plot-service-20260816/internal/domain"
)

type MemoryRepository struct {
	mu       sync.RWMutex
	members  map[string]domain.Member
	plots    map[string]domain.Plot
	bookings map[string]domain.Booking
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		members: map[string]domain.Member{}, plots: map[string]domain.Plot{}, bookings: map[string]domain.Booking{},
	}
}

func (r *MemoryRepository) SaveMember(ctx context.Context, member domain.Member) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.members[member.ID] = member
	return nil
}

func (r *MemoryRepository) FindMember(ctx context.Context, id string) (domain.Member, bool, error) {
	if err := ctx.Err(); err != nil {
		return domain.Member{}, false, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	member, found := r.members[id]
	return member, found, nil
}

func (r *MemoryRepository) SavePlot(ctx context.Context, plot domain.Plot) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.plots[plot.ID] = plot
	return nil
}

func (r *MemoryRepository) FindPlot(ctx context.Context, id string) (domain.Plot, bool, error) {
	if err := ctx.Err(); err != nil {
		return domain.Plot{}, false, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	plot, found := r.plots[id]
	return plot, found, nil
}

func (r *MemoryRepository) SaveBooking(ctx context.Context, booking domain.Booking) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.bookings[booking.ID] = booking
	return nil
}

func (r *MemoryRepository) FindBooking(ctx context.Context, id string) (domain.Booking, bool, error) {
	if err := ctx.Err(); err != nil {
		return domain.Booking{}, false, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	booking, found := r.bookings[id]
	return booking, found, nil
}

func (r *MemoryRepository) ListBookings(ctx context.Context, from, to time.Time) ([]domain.Booking, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	bookings := make([]domain.Booking, 0, len(r.bookings))
	for _, booking := range r.bookings {
		if isDateInRange(booking.Date, from, to) {
			bookings = append(bookings, booking)
		}
	}
	sort.Slice(bookings, func(i, j int) bool { return bookings[i].ID < bookings[j].ID })
	return bookings, nil
}

func isDateInRange(date, from, to time.Time) bool {
	return compareCalendarDate(date, from) >= 0 && compareCalendarDate(date, to) <= 0
}

func compareCalendarDate(left, right time.Time) int {
	leftYear, leftMonth, leftDay := left.Date()
	rightYear, rightMonth, rightDay := right.Date()
	if leftYear != rightYear {
		return leftYear - rightYear
	}
	if leftMonth != rightMonth {
		return int(leftMonth - rightMonth)
	}
	return leftDay - rightDay
}

func (r *MemoryRepository) UpdateBooking(ctx context.Context, booking domain.Booking) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.bookings[booking.ID] = booking
	return nil
}
