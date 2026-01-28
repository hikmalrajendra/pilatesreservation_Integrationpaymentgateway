package handlers

import (
	"net/http"
	"strconv"

	"pilates-reservation-backend/models"
	"pilates-reservation-backend/services"

	"github.com/gin-gonic/gin"
)

type ReservationHandler struct {
	service *services.ReservationService
}

func NewReservationHandler(service *services.ReservationService) *ReservationHandler {
	return &ReservationHandler{service: service}
}

func (h *ReservationHandler) GetAvailability(c *gin.Context) {
	date := c.Query("date")
	if date == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "date is required"})
		return
	}

	availability, err := h.service.GetAvailability(date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"date":       date,
		"time_slots": availability,
	})
}


func (h *ReservationHandler) GetCourts(c *gin.Context) {
	date := c.Query("date")
	timeSlot := c.Query("time_slot")

	if date == "" || timeSlot == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "date and time_slot are required"})
		return
	}

	courts, err := h.service.GetAvailableCourts(date, timeSlot)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"courts": courts})
}

func (h *ReservationHandler) CreateReservation(c *gin.Context) {
	var req models.Reservation

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate field wajib diisi
	if req.Date == "" || req.TimeSlot == "" || req.CourtID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "date, time_slot, and court_id are required"})
		return
	}

	if req.CustomerName == "" || req.CustomerEmail == "" || req.CustomerPhone == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "customer details are required"})
		return
	}

	// Validasi total_amount 
	if req.TotalAmount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "total_amount must be greater than 0"})
		return
	}

	reservation, paymentURL, err := h.service.CreateReservation(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"reservation": reservation,
		"payment_url": paymentURL,
	})
}

/
func (h *ReservationHandler) GetReservation(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid reservation id"})
		return
	}

	reservation, err := h.service.GetReservation(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "reservation not found"})
		return
	}

	c.JSON(http.StatusOK, reservation)
}

// MidtransNotification godoc
// @Summary Midtrans payment notification
// @Description Handle payment notification from Midtrans
// @Tags payment
// @Accept json
// @Param notification body map[string]interface{} true "Midtrans notification"
// @Success 200 {object} map[string]interface{}
// @Router /api/payment/notification [post]
func (h *ReservationHandler) MidtransNotification(c *gin.Context) {
	var notification map[string]interface{}

	if err := c.ShouldBindJSON(&notification); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderID, ok := notification["order_id"].(string)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "order_id is required"})
		return
	}

	transactionStatus, ok := notification["transaction_status"].(string)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "transaction_status is required"})
		return
	}

	err := h.service.UpdatePaymentStatus(orderID, transactionStatus)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "notification processed"})
}

// UpdatePaymentStatus godoc
// @Summary Update payment status manually (for testing)
// @Description Update payment status manually
// @Tags payment
// @Param id path int true "Reservation ID"
// @Param status body map[string]string true "Payment status"
// @Success 200 {object} map[string]interface{}
// @Router /api/reservations/{id}/payment [post]
func (h *ReservationHandler) UpdatePaymentStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid reservation id"})
		return
	}

	var req struct {
		Status string `json:"status"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	reservation, err := h.service.GetReservation(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "reservation not found"})
		return
	}

	err = h.service.UpdatePaymentStatus(reservation.OrderID, req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "payment status updated"})
}