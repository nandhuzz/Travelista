package models

import (
	"time"
)

type Payment struct {
	ID                   string     `json:"id"`
	BookingID            string     `json:"booking_id"`
	UserID               string     `json:"user_id"`
	PaymentMethod        string     `json:"payment_method"`
	PaymentGateway       string     `json:"payment_gateway"`
	TransactionID        string     `json:"transaction_id"`
	GatewayTransactionID string     `json:"gateway_transaction_id"`
	Amount               float64    `json:"amount"`
	Currency             string     `json:"currency"`
	Status               string     `json:"status"`
	PaymentType          string     `json:"payment_type"`
	GatewayResponse      string     `json:"gateway_response"` // JSONB stored as string
	FailureReason        string     `json:"failure_reason"`
	PaidAt               *time.Time `json:"paid_at,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

type CreatePaymentRequest struct {
	BookingID      string  `json:"booking_id" binding:"required"`
	PaymentMethod  string  `json:"payment_method" binding:"required"`
	PaymentGateway string  `json:"payment_gateway" binding:"required"`
	Amount         float64 `json:"amount" binding:"required,min=0"`
	Currency       string  `json:"currency"`
	PaymentType    string  `json:"payment_type"`
}

type PaymentInitiateResponse struct {
	PaymentID     string `json:"payment_id"`
	TransactionID string `json:"transaction_id"`
	OrderID       string `json:"order_id"`
	Amount        float64 `json:"amount"`
	Currency      string `json:"currency"`
	GatewayKey    string `json:"gateway_key"`
	GatewayData   interface{} `json:"gateway_data"`
}

type PaymentVerifyRequest struct {
	PaymentID            string `json:"payment_id" binding:"required"`
	GatewayTransactionID string `json:"gateway_transaction_id" binding:"required"`
	GatewaySignature     string `json:"gateway_signature"`
	GatewayResponse      string `json:"gateway_response"`
}

type PaymentVerifyResponse struct {
	Success       bool      `json:"success"`
	PaymentID     string    `json:"payment_id"`
	BookingID     string    `json:"booking_id"`
	Status        string    `json:"status"`
	Amount        float64   `json:"amount"`
	PaidAt        time.Time `json:"paid_at"`
	FailureReason string    `json:"failure_reason,omitempty"`
}

type Refund struct {
	ID              string     `json:"id"`
	PaymentID       string     `json:"payment_id"`
	BookingID       string     `json:"booking_id"`
	UserID          string     `json:"user_id"`
	RefundAmount    float64    `json:"refund_amount"`
	RefundReason    string     `json:"refund_reason"`
	RefundMethod    string     `json:"refund_method"`
	GatewayRefundID string     `json:"gateway_refund_id"`
	Status          string     `json:"status"`
	ProcessedAt     *time.Time `json:"processed_at,omitempty"`
	ProcessedBy     string     `json:"processed_by"`
	GatewayResponse string     `json:"gateway_response"` // JSONB stored as string
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type CreateRefundRequest struct {
	PaymentID    string  `json:"payment_id" binding:"required"`
	RefundAmount float64 `json:"refund_amount" binding:"required,min=0"`
	RefundReason string  `json:"refund_reason" binding:"required"`
}

type RefundResponse struct {
	RefundID        string    `json:"refund_id"`
	PaymentID       string    `json:"payment_id"`
	BookingID       string    `json:"booking_id"`
	RefundAmount    float64   `json:"refund_amount"`
	Status          string    `json:"status"`
	GatewayRefundID string    `json:"gateway_refund_id"`
	ProcessedAt     time.Time `json:"processed_at"`
}

// Made with Bob