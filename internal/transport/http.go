package transport

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/1260124186-cc/garden-plot-service-20260816/internal/domain"
	"github.com/1260124186-cc/garden-plot-service-20260816/internal/service"
)

type Handler struct {
	bookings *service.BookingService
	reports  *service.ReportService
}

func NewHandler(bookings *service.BookingService, reports *service.ReportService) http.Handler {
	return &Handler{bookings: bookings, reports: reports}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/health":
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	case r.Method == http.MethodPost && r.URL.Path == "/members":
		h.createMember(w, r)
	case r.Method == http.MethodPost && r.URL.Path == "/plots":
		h.createPlot(w, r)
	case r.Method == http.MethodPost && r.URL.Path == "/bookings":
		h.reserve(w, r)
	case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/bookings/") && strings.HasSuffix(r.URL.Path, "/check-in"):
		h.checkIn(w, r)
	case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/bookings/"):
		h.cancel(w, r)
	case r.Method == http.MethodGet && r.URL.Path == "/reports/usage":
		h.usage(w, r)
	default:
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "route not found"})
	}
}

func (h *Handler) createMember(w http.ResponseWriter, r *http.Request) {
	var member domain.Member
	if !decode(w, r, &member) {
		return
	}
	if err := h.bookings.AddMember(r.Context(), member); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, member)
}

func (h *Handler) createPlot(w http.ResponseWriter, r *http.Request) {
	var plot domain.Plot
	if !decode(w, r, &plot) {
		return
	}
	if err := h.bookings.AddPlot(r.Context(), plot); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, plot)
}

func (h *Handler) reserve(w http.ResponseWriter, r *http.Request) {
	var request struct {
		MemberID string `json:"member_id"`
		PlotID   string `json:"plot_id"`
		Date     string `json:"date"`
		Hours    int    `json:"hours"`
	}
	if !decode(w, r, &request) {
		return
	}
	date, err := time.Parse(time.DateOnly, request.Date)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "date must use YYYY-MM-DD"})
		return
	}
	booking, err := h.bookings.Reserve(r.Context(), request.MemberID, request.PlotID, date, request.Hours)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, booking)
}

func (h *Handler) checkIn(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/bookings/"), "/check-in")
	booking, err := h.bookings.CheckIn(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, booking)
}

func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/bookings/")
	booking, err := h.bookings.Cancel(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, booking)
}

func (h *Handler) usage(w http.ResponseWriter, r *http.Request) {
	from, err := time.Parse(time.DateOnly, r.URL.Query().Get("from"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "from must use YYYY-MM-DD"})
		return
	}
	to, err := time.Parse(time.DateOnly, r.URL.Query().Get("to"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "to must use YYYY-MM-DD"})
		return
	}
	report, err := h.reports.Usage(r.Context(), from, to)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func decode(w http.ResponseWriter, r *http.Request, target any) bool {
	defer r.Body.Close()
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON request"})
		return false
	}
	return true
}

func writeError(w http.ResponseWriter, err error) {
	writeJSON(w, statusForError(err), map[string]string{"error": err.Error()})
}

// statusForError 把业务错误映射为对应的客户端状态码，
// 未识别的错误一律视为服务端故障，避免把存储层异常误报为客户端问题。
func statusForError(err error) int {
	switch {
	case errors.Is(err, service.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, service.ErrPlotUnavailable),
		errors.Is(err, service.ErrInvalidState),
		errors.Is(err, domain.ErrInvalidMember),
		errors.Is(err, domain.ErrInvalidPlot),
		errors.Is(err, domain.ErrInvalidBooking):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
