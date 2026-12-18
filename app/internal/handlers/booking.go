package handlers

import (
	"errors"
	"form/internal/booking"
	"form/internal/middleware"
	"form/internal/models"
	"form/internal/repository"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type bookingHandler struct {
	forms *repository.FormRepository
	svc   *booking.Service
}

// RegisterBooking returns the handlers of meeting booking: the dashboard side (admins) and
// the public side that a lead's token opens.
func RegisterBooking(forms *repository.FormRepository, svc *booking.Service) *bookingHandler {
	return &bookingHandler{forms: forms, svc: svc}
}

func respondBookingInvalid(c *gin.Context, details []string) {
	c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "invalid booking", "details": details})
}

func respondBookingError(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, booking.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
	case errors.Is(err, booking.ErrDuplicate):
		c.JSON(http.StatusConflict, gin.H{"error": "duplicate_pipedrive_user"})
	default:
		log.Printf("%s: %v", op, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}

func (h *bookingHandler) ListSellers(c *gin.Context) {
	company := middleware.CompanyID(c)
	list, err := h.svc.ListSellers(c.Request.Context(), company)
	if err != nil {
		respondBookingError(c, "list booking sellers", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"sellers": list, "google": h.svc.Google.Allowed(company)})
}

type sellerInput struct {
	Name            string                 `json:"name"`
	Email           string                 `json:"email"`
	PipedriveUserID int64                  `json:"pipedrive_user_id"`
	Hours           map[string][][2]string `json:"hours"`
	Active          *bool                  `json:"active"`
}

func (h *bookingHandler) readSeller(c *gin.Context) (*models.BookingSeller, bool) {
	var in sellerInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return nil, false
	}
	x := &models.BookingSeller{ID: c.Param("id"), Name: in.Name, Email: in.Email, PipedriveUserID: in.PipedriveUserID, Hours: in.Hours, Active: true}
	if in.Active != nil {
		x.Active = *in.Active
	}
	if problems := booking.ValidateSeller(x); len(problems) > 0 {
		respondBookingInvalid(c, problems)
		return nil, false
	}
	return x, true
}

func (h *bookingHandler) CreateSeller(c *gin.Context) {
	x, ok := h.readSeller(c)
	if !ok {
		return
	}
	x.ID = ""
	if err := h.svc.CreateSeller(c.Request.Context(), middleware.CompanyID(c), x); err != nil {
		respondBookingError(c, "create booking seller", err)
		return
	}
	c.JSON(http.StatusCreated, x)
}

func (h *bookingHandler) UpdateSeller(c *gin.Context) {
	x, ok := h.readSeller(c)
	if !ok {
		return
	}
	if err := h.svc.UpdateSeller(c.Request.Context(), middleware.CompanyID(c), x); err != nil {
		respondBookingError(c, "update booking seller", err)
		return
	}
	c.JSON(http.StatusOK, x)
}

func (h *bookingHandler) DeleteSeller(c *gin.Context) {
	deactivated, err := h.svc.DeleteSeller(c.Request.Context(), middleware.CompanyID(c), c.Param("id"))
	if err != nil {
		respondBookingError(c, "delete booking seller", err)
		return
	}
	if deactivated {
		c.JSON(http.StatusOK, gin.H{"deactivated": true})
		return
	}
	c.Status(http.StatusNoContent)
}

// companyToken is the company's Pipedrive token, or "" after writing 409.
func (h *bookingHandler) companyToken(c *gin.Context) string {
	token, _ := h.svc.Pipedrive.PipedriveToken(c.Request.Context(), middleware.CompanyID(c))
	if token == "" {
		c.JSON(http.StatusConflict, gin.H{"error": "pipedrive_not_connected"})
	}
	return token
}

func (h *bookingHandler) PipedriveUsers(c *gin.Context) {
	token := h.companyToken(c)
	if token == "" {
		return
	}
	out, err := h.svc.Pipedrive.Users(c.Request.Context(), token)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": out})
}

// DealLabels lists the labels a deal can have, for the labels added after booking.
func (h *bookingHandler) DealLabels(c *gin.Context) {
	token := h.companyToken(c)
	if token == "" {
		return
	}
	options, err := h.svc.Pipedrive.DealLabels(c.Request.Context(), token)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	type label struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	out := make([]label, 0, len(options))
	for _, o := range options {
		out = append(out, label{o.ID, o.Label})
	}
	c.JSON(http.StatusOK, gin.H{"data": out})
}

func (h *bookingHandler) respondConfig(c *gin.Context, status int, formID string) {
	ctx, company := c.Request.Context(), middleware.CompanyID(c)
	cfg, err := h.svc.GetConfig(ctx, formID, company)
	if err != nil {
		respondBookingError(c, "get booking config", err)
		return
	}
	problems, err := h.svc.Problems(ctx, formID, company)
	if err != nil {
		respondBookingError(c, "booking problems", err)
		return
	}
	c.JSON(status, gin.H{"config": cfg, "problems": problems})
}

func (h *bookingHandler) GetConfig(c *gin.Context) {
	form, ok := ownedForm(c, h.forms, "get booking config")
	if !ok {
		return
	}
	h.respondConfig(c, http.StatusOK, form.ID)
}

func (h *bookingHandler) SaveConfig(c *gin.Context) {
	form, ok := ownedForm(c, h.forms, "save booking config")
	if !ok {
		return
	}
	var cfg models.BookingConfig
	if err := c.ShouldBindJSON(&cfg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}
	details, err := h.svc.ValidateConfig(c.Request.Context(), middleware.CompanyID(c), &cfg)
	if err != nil {
		respondBookingError(c, "validate booking config", err)
		return
	}
	if len(details) > 0 {
		respondBookingInvalid(c, details)
		return
	}
	if err := h.svc.SaveConfig(c.Request.Context(), form.ID, &cfg); err != nil {
		respondBookingError(c, "save booking config", err)
		return
	}
	h.respondConfig(c, http.StatusOK, form.ID)
}

// Public side ---------------------------------------------------------------------

func (h *bookingHandler) respondPublic(c *gin.Context, op string, err error) {
	var booked booking.AlreadyBooked
	switch {
	case errors.Is(err, booking.ErrInvalidToken):
		c.JSON(http.StatusForbidden, gin.H{"error": "invalid token"})
	case errors.As(err, &booked):
		c.JSON(http.StatusConflict, gin.H{"error": "already booked", "booking": booked.Booking})
	case errors.Is(err, booking.ErrSlotTaken):
		c.JSON(http.StatusConflict, gin.H{"error": "slot taken"})
	case errors.Is(err, booking.ErrNotOffered):
		c.JSON(http.StatusNotFound, gin.H{"error": "booking not available"})
	case errors.Is(err, booking.ErrUnavailable):
		c.JSON(http.StatusBadGateway, gin.H{"error": "booking failed"})
	default:
		log.Printf("%s: %v", op, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}

func (h *bookingHandler) Slots(c *gin.Context) {
	var in struct {
		Token string `json:"token" binding:"required"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	if c.ShouldBindJSON(&in) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}
	minutes, slots, err := h.svc.Slots(c.Request.Context(), in.Token)
	if err != nil {
		h.respondPublic(c, "booking slots", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"minutes": minutes, "slots": slots})
}

func (h *bookingHandler) Book(c *gin.Context) {
	var in struct {
		Token string `json:"token" binding:"required"`
		Start string `json:"start" binding:"required"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	if c.ShouldBindJSON(&in) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}
	start, err := time.Parse(time.RFC3339, in.Start)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}
	out, err := h.svc.Book(c.Request.Context(), in.Token, start)
	if err != nil {
		h.respondPublic(c, "book meeting", err)
		return
	}
	c.JSON(http.StatusOK, out)
}
