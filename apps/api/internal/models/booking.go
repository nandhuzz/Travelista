package models

import (
	"time"
)

type Booking struct {
	ID                 string     `json:"id"`
	BookingNumber      string     `json:"booking_number"`
	UserID             string     `json:"user_id"`
	PackageID          string     `json:"package_id"`
	AgentID            string     `json:"agent_id"`
	BookingDate        time.Time  `json:"booking_date"`
	TravelStartDate    time.Time  `json:"travel_start_date"`
	TravelEndDate      time.Time  `json:"travel_end_date"`
	NumberOfTravelers  int        `json:"number_of_travelers"`
	TotalAmount        float64    `json:"total_amount"`
	DiscountAmount     float64    `json:"discount_amount"`
	TaxAmount          float64    `json:"tax_amount"`
	FinalAmount        float64    `json:"final_amount"`
	Currency           string     `json:"currency"`
	PaymentStatus      string     `json:"payment_status"`
	BookingStatus      string     `json:"booking_status"`
	SpecialRequests    string     `json:"special_requests"`
	CancellationReason string     `json:"cancellation_reason"`
	CancelledAt        *time.Time `json:"cancelled_at,omitempty"`
	CancelledBy        string     `json:"cancelled_by"`
	RefundAmount       float64    `json:"refund_amount"`
	RefundStatus       string     `json:"refund_status"`
	Metadata           string     `json:"metadata"` // JSONB stored as string
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type CreateBookingRequest struct {
	PackageID         string    `json:"package_id" binding:"required"`
	TravelStartDate   time.Time `json:"travel_start_date" binding:"required"`
	TravelEndDate     time.Time `json:"travel_end_date" binding:"required"`
	NumberOfTravelers int       `json:"number_of_travelers" binding:"required,min=1"`
	SpecialRequests   string    `json:"special_requests"`
	Travelers         []BookingTravelerRequest `json:"travelers" binding:"required,dive"`
}

type BookingTravelerRequest struct {
	FirstName           string `json:"first_name" binding:"required"`
	LastName            string `json:"last_name" binding:"required"`
	DateOfBirth         string `json:"date_of_birth"`
	Gender              string `json:"gender"`
	IDType              string `json:"id_type"`
	IDNumber            string `json:"id_number"`
	Nationality         string `json:"nationality"`
	PassportNumber      string `json:"passport_number"`
	PassportExpiry      string `json:"passport_expiry"`
	EmergencyContact    string `json:"emergency_contact"` // JSON string
	SpecialRequirements string `json:"special_requirements"`
}

type BookingTraveler struct {
	ID                  string    `json:"id"`
	BookingID           string    `json:"booking_id"`
	FirstName           string    `json:"first_name"`
	LastName            string    `json:"last_name"`
	DateOfBirth         *time.Time `json:"date_of_birth,omitempty"`
	Gender              string    `json:"gender"`
	IDType              string    `json:"id_type"`
	IDNumber            string    `json:"id_number"`
	Nationality         string    `json:"nationality"`
	PassportNumber      string    `json:"passport_number"`
	PassportExpiry      *time.Time `json:"passport_expiry,omitempty"`
	EmergencyContact    string    `json:"emergency_contact"` // JSONB stored as string
	SpecialRequirements string    `json:"special_requirements"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type UpdateBookingStatusRequest struct {
	BookingStatus      string `json:"booking_status"`
	CancellationReason string `json:"cancellation_reason"`
}

type BookingWithDetails struct {
	Booking
	Package   *Package          `json:"package,omitempty"`
	Travelers []BookingTraveler `json:"travelers,omitempty"`
	Payments  []Payment         `json:"payments,omitempty"`
}

// Made with Bob