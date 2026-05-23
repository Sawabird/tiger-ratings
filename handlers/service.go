package handlers

import (
	"tiger-ratings/database"
)

type RatingHandler struct {
	repo *database.RatingRepo
}

func NewRatingHandler(repo *database.RatingRepo) *RatingHandler {
	return &RatingHandler{repo: repo}
}

func (h *RatingHandler) CreateReview() {
}
