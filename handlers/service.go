package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"tiger-ratings/database"
	"tiger-ratings/models"
)

type RatingHandler struct {
	repo *database.RatingRepo
}

func NewRatingHandler(repo *database.RatingRepo) *RatingHandler {
	return &RatingHandler{repo: repo}
}

func (h *RatingHandler) CreateReview(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	var review = new(models.Review)

	err := json.NewDecoder(r.Body).Decode(&review)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if review.Difficulty > 5 || review.Difficulty < 1 {
		http.Error(w, "Bad Request", http.StatusBadRequest)
	}
	if len(review.Comment) > 200 {
		http.Error(w, "Bad Request", http.StatusBadRequest)
	}

	h.repo.CreateReview(ctx, review.Difficulty, review.TeacherID, review.Comment)
}
