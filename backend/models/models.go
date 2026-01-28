package models

import (
	"time"
	"gorm.io/gorm"
)

type Court struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Name      string         `json:"name" gorm:"not null"`
	Capacity  int            `json:"capacity" gorm:"not null"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type Reservation struct {
	ID            uint           `json:"id" gorm:"primaryKey"`
	Date          string         `json:"date" gorm:"not null;index"`
	TimeSlot      string         `json:"time_slot" gorm:"not null;index"`
	CourtID       uint           `json:"court_id" gorm:"not null;index"`
	Court         Court          `json:"court,omitempty" gorm:"foreignKey:CourtID"`
	CustomerName  string         `json:"customer_name" gorm:"not null"`
	CustomerEmail string         `json:"customer_email" gorm:"not null"`
	CustomerPhone string         `json:"customer_phone" gorm:"not null"`
	Status        string         `json:"status" gorm:"default:'pending'"` // pending, confirmed, cancelled
	PaymentStatus string         `json:"payment_status" gorm:"default:'pending'"` // pending, paid, failed
	OrderID       string         `json:"order_id" gorm:"unique"`
	TotalAmount   float64        `json:"total_amount" gorm:"not null"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
}

// TimeSlot represents available time slots
var TimeSlots = []string{
	"07:00", "08:00", "09:00", "10:00", "11:00",
	"13:00", "14:00", "15:00", "16:00", "17:00",
	"18:00", "19:00", "20:00",
}

type TimeSlotAvailability struct {
	Time            string `json:"time"`
	IsAvailable     bool   `json:"is_available"`
	AvailableCourts int    `json:"available_courts"`
}

type CourtAvailability struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Capacity    int    `json:"capacity"`
	IsAvailable bool   `json:"is_available"`
}