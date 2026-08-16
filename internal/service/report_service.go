package service

import (
	"context"
	"time"

	"github.com/1260124186-cc/garden-plot-service-20260816/internal/domain"
)

type ReportService struct {
	repository Repository
}

func NewReportService(repository Repository) *ReportService {
	return &ReportService{repository: repository}
}

func (s *ReportService) Usage(ctx context.Context, from, to time.Time) (domain.UsageReport, error) {
	if err := ctx.Err(); err != nil {
		return domain.UsageReport{}, err
	}
	bookings, err := s.repository.ListBookings(ctx, from, to)
	if err != nil {
		return domain.UsageReport{}, err
	}
	if err := ctx.Err(); err != nil {
		return domain.UsageReport{}, err
	}
	report := domain.UsageReport{From: from, To: to}
	for _, booking := range bookings {
		if err := ctx.Err(); err != nil {
			return domain.UsageReport{}, err
		}
		switch booking.Status {
		case domain.BookingScheduled:
			report.Scheduled++
			report.ReservedHours += booking.Hours
		case domain.BookingCheckedIn:
			report.CheckedIn++
			report.ReservedHours += booking.Hours
		case domain.BookingCanceled:
			report.Canceled++
		}
	}
	return report, nil
}
