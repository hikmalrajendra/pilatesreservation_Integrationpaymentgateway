package repositories

import (
	"pilates-reservation-backend/models"
	"gorm.io/gorm"
)

type ReservationRepository struct {
	db *gorm.DB
}

func NewReservationRepository(db *gorm.DB) *ReservationRepository {
	return &ReservationRepository{db: db}
}

func (r *ReservationRepository) GetReservationsByDateAndTime(date, timeSlot string) ([]models.Reservation, error) {
	var reservations []models.Reservation
	err := r.db.Where("date = ? AND time_slot = ? AND status != ?", date, timeSlot, "cancelled").
		Find(&reservations).Error
	return reservations, err
}

func (r *ReservationRepository) GetReservationsByCourt(date, timeSlot string, courtID uint) ([]models.Reservation, error) {
	var reservations []models.Reservation
	err := r.db.Where("date = ? AND time_slot = ? AND court_id = ? AND status != ?", 
		date, timeSlot, courtID, "cancelled").Find(&reservations).Error
	return reservations, err
}

func (r *ReservationRepository) Create(reservation *models.Reservation) error {
	return r.db.Create(reservation).Error
}

func (r *ReservationRepository) GetByID(id uint) (*models.Reservation, error) {
	var reservation models.Reservation
	err := r.db.Preload("Court").First(&reservation, id).Error
	return &reservation, err
}

func (r *ReservationRepository) GetByOrderID(orderID string) (*models.Reservation, error) {
	var reservation models.Reservation
	err := r.db.Preload("Court").Where("order_id = ?", orderID).First(&reservation).Error
	return &reservation, err
}

func (r *ReservationRepository) Update(reservation *models.Reservation) error {
	return r.db.Save(reservation).Error
}

type CourtRepository struct {
	db *gorm.DB
}

func NewCourtRepository(db *gorm.DB) *CourtRepository {
	return &CourtRepository{db: db}
}

func (r *CourtRepository) GetAll() ([]models.Court, error) {
	var courts []models.Court
	err := r.db.Find(&courts).Error
	return courts, err
}

func (r *CourtRepository) GetByID(id uint) (*models.Court, error) {
	var court models.Court
	err := r.db.First(&court, id).Error
	return &court, err
}