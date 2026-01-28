package services

import (
	"errors"
	"fmt"
	"time"

	"pilates-reservation-backend/models"
	"pilates-reservation-backend/repositories"

	"github.com/google/uuid"
	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/snap"
)

type ReservationService struct {
	reservationRepo *repositories.ReservationRepository
	courtRepo       *repositories.CourtRepository
	snapClient      snap.Client
}

func NewReservationService(
	reservationRepo *repositories.ReservationRepository,
	courtRepo *repositories.CourtRepository,
	serverKey string,
) *ReservationService {
	// Validate server key
	if serverKey == "" {
		panic("MIDTRANS_SERVER_KEY is required. Please set it in .env file")
	}

	// Initialize Midtrans Snap client
	var snapClient snap.Client
	snapClient.New(serverKey, midtrans.Sandbox)

	return &ReservationService{
		reservationRepo: reservationRepo,
		courtRepo:       courtRepo,
		snapClient:      snapClient,
	}
}

func (s *ReservationService) GetAvailability(date string) ([]models.TimeSlotAvailability, error) {
	var availability []models.TimeSlotAvailability

	// Get all courts
	courts, err := s.courtRepo.GetAll()
	if err != nil {
		return nil, err
	}

	totalCourts := len(courts)

	for _, timeSlot := range models.TimeSlots {
		// Get reservations for this time slot
		reservations, err := s.reservationRepo.GetReservationsByDateAndTime(date, timeSlot)
		if err != nil {
			return nil, err
		}

		availableCourts := totalCourts - len(reservations)
		isAvailable := availableCourts > 0

		availability = append(availability, models.TimeSlotAvailability{
			Time:            timeSlot,
			IsAvailable:     isAvailable,
			AvailableCourts: availableCourts,
		})
	}

	return availability, nil
}

func (s *ReservationService) GetAvailableCourts(date, timeSlot string) ([]models.CourtAvailability, error) {
	// Get all courts
	courts, err := s.courtRepo.GetAll()
	if err != nil {
		return nil, err
	}

	// Get reservations for this time slot
	reservations, err := s.reservationRepo.GetReservationsByDateAndTime(date, timeSlot)
	if err != nil {
		return nil, err
	}

	// Create a map of reserved court IDs
	reservedCourts := make(map[uint]bool)
	for _, reservation := range reservations {
		reservedCourts[reservation.CourtID] = true
	}

	// Build availability list
	var availability []models.CourtAvailability
	for _, court := range courts {
		availability = append(availability, models.CourtAvailability{
			ID:          court.ID,
			Name:        court.Name,
			Capacity:    court.Capacity,
			IsAvailable: !reservedCourts[court.ID],
		})
	}

	return availability, nil
}

func (s *ReservationService) CreateReservation(req models.Reservation) (*models.Reservation, string, error) {
	// Validate court availability
	reservations, err := s.reservationRepo.GetReservationsByCourt(req.Date, req.TimeSlot, req.CourtID)
	if err != nil {
		return nil, "", err
	}

	if len(reservations) > 0 {
		return nil, "", errors.New("court is not available for the selected time")
	}

	// Get court details
	court, err := s.courtRepo.GetByID(req.CourtID)
	if err != nil {
		return nil, "", err
	}

	// Generate order ID
	orderID := fmt.Sprintf("PIL-%s-%d", time.Now().Format("20060102150405"), uuid.New().ID())

	// Set reservation details
	req.OrderID = orderID
	req.Status = "pending"
	req.PaymentStatus = "pending"

	// Create reservation
	err = s.reservationRepo.Create(&req)
	if err != nil {
		return nil, "", err
	}

	// Create Midtrans transaction
	snapReq := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  orderID,
			GrossAmt: int64(req.TotalAmount),
		},
		CustomerDetail: &midtrans.CustomerDetails{
			FName: req.CustomerName,
			Email: req.CustomerEmail,
			Phone: req.CustomerPhone,
		},
		Items: &[]midtrans.ItemDetails{
			{
				ID:    fmt.Sprintf("court-%d", court.ID),
				Name:  fmt.Sprintf("Pilates Session - %s", court.Name),
				Price: int64(req.TotalAmount),
				Qty:   1,
			},
		},
	}

	// Debug logging
	fmt.Printf("Creating Midtrans transaction:\n")
	fmt.Printf("  Order ID: %s\n", orderID)
	fmt.Printf("  Amount: %d\n", int64(req.TotalAmount))
	fmt.Printf("  Customer: %s (%s)\n", req.CustomerName, req.CustomerEmail)

	snapResp, err := s.snapClient.CreateTransaction(snapReq)

	// Cek apakah response valid (ada token atau redirect_url)
	if snapResp != nil && (snapResp.Token != "" || snapResp.RedirectURL != "") {
		fmt.Printf("Midtrans transaction created successfully!\n")
		fmt.Printf("  Token: %s\n", snapResp.Token)
		fmt.Printf("  RedirectURL: %s\n", snapResp.RedirectURL)
		
		// Construct redirect URL
		redirectURL := snapResp.RedirectURL
		if redirectURL == "" && snapResp.Token != "" {
			// Jika RedirectURL kosong, construct manual dari token
			redirectURL = fmt.Sprintf("https://app.sandbox.midtrans.com/snap/v4/redirection/%s", snapResp.Token)
			fmt.Printf("  Constructed URL from token: %s\n", redirectURL)
		}
		
		if redirectURL != "" {
			fmt.Printf("Payment URL ready: %s\n", redirectURL)
			return &req, redirectURL, nil
		}
	}

	// Jika response tidak valid, cek error
	if err != nil {
		fmt.Printf("Midtrans API error: %v\n", err)
		return nil, "", fmt.Errorf("failed to create payment: %v", err)
	}

	// Jika tidak ada error tapi response kosong/tidak valid
	fmt.Printf("Midtrans response is invalid: no token or redirect URL\n")
	return nil, "", fmt.Errorf("failed to create payment: invalid response from Midtrans")
}

func (s *ReservationService) UpdatePaymentStatus(orderID, status string) error {
	reservation, err := s.reservationRepo.GetByOrderID(orderID)
	if err != nil {
		return err
	}

	// Update payment status based on Midtrans status
	switch status {
	case "capture", "settlement":
		reservation.PaymentStatus = "paid"
		reservation.Status = "confirmed"
	case "deny", "cancel", "expire":
		reservation.PaymentStatus = "failed"
		reservation.Status = "cancelled"
	case "pending":
		reservation.PaymentStatus = "pending"
	}

	return s.reservationRepo.Update(reservation)
}

func (s *ReservationService) GetReservation(id uint) (*models.Reservation, error) {
	return s.reservationRepo.GetByID(id)
}