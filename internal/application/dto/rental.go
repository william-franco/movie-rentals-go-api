package dto

// CreateRentalRequest is the body for POST /rentals.
type CreateRentalRequest struct {
	MovieID    int64  `json:"movie_id" example:"1"`
	PriceCents int64  `json:"price_cents" example:"999"`
	DueDate    string `json:"due_date" example:"2026-12-01"`
}

// ReturnRentalRequest optionally sets the return date (YYYY-MM-DD).
type ReturnRentalRequest struct {
	ReturnedAt string `json:"returned_at,omitempty" example:"2026-12-05"`
}

// RentalResponse is a rental in JSON.
type RentalResponse struct {
	ID                 int64  `json:"id"`
	MovieID            int64  `json:"movie_id"`
	RentedByClientID   int64  `json:"rented_by_client_id"`
	PriceCents         int64  `json:"price_cents"`
	DueDate            string `json:"due_date"`
	ReturnedAt         string `json:"returned_at,omitempty"`
	FineCents          int64  `json:"fine_cents"`
	Status             string `json:"status" example:"open"`
	Overdue            bool   `json:"overdue"`
	ProjectedFineCents int64  `json:"projected_fine_cents,omitempty"`
	CreatedAt          string `json:"created_at"`
	UpdatedAt          string `json:"updated_at"`
}

// RentalListResponse wraps rentals.
type RentalListResponse struct {
	Items  []RentalResponse `json:"items"`
	Limit  int              `json:"limit"`
	Offset int              `json:"offset"`
}