package dto

// CreateMovieRequest is the body for POST /movies.
type CreateMovieRequest struct {
	Title       string `json:"title" example:"Cidade de Deus"`
	Director    string `json:"director" example:"Fernando Meirelles"`
	ReleaseYear *int   `json:"release_year,omitempty" example:"2002"`
}

// MovieResponse is a single movie in JSON.
type MovieResponse struct {
	ID              int64  `json:"id" example:"1"`
	Title           string `json:"title"`
	Director        string `json:"director"`
	ReleaseYear     *int   `json:"release_year,omitempty"`
	CreatedByUserID int64  `json:"created_by_user_id"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

// MovieListResponse wraps a list of movies.
type MovieListResponse struct {
	Items  []MovieResponse `json:"items"`
	Limit  int             `json:"limit"`
	Offset int             `json:"offset"`
}