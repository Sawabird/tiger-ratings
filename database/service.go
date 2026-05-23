package database

import (
	"context"

	"tiger-ratings/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RatingRepo struct {
	db *pgxpool.Pool
}

func NewRatingRepo(db *pgxpool.Pool) *RatingRepo {
	return &RatingRepo{db: db}
}

func (r *RatingRepo) CreateTeacher(ctx context.Context, name string, department string, courses []string) error {
	_, err := r.db.Exec(ctx, "INSERT INTO Teacher (name, department, courses) VALUES ($1, $2, $3)",
		name, department, courses)
	return err
}

func (r *RatingRepo) GetTeacherByID(ctx context.Context, id int) (*models.Teacher, error) {
	row := r.db.QueryRow(ctx, "SELECT * FROM teacher where id = $1", id)
	var t models.Teacher
	err := row.Scan(&t.ID, &t.Name, &t.Department, &t.Courses)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *RatingRepo) GetReviewsByTeacher(ctx context.Context, tID int) ([]models.Review, error) {
	rows, err := r.db.Query(ctx, "SELECT id, teacherID, difficulty FROM Review where teacherId = $1", tID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Review

	for rows.Next() {
		var rev models.Review
		err := rows.Scan(&rev.ID, &rev.Difficulty, &rev.TeacherID, &rev.Comment)
		if err != nil {
			return nil, err
		}
		out = append(out, rev)
	}
	return out, nil
}

func (r *RatingRepo) CreateReview(ctx context.Context, difficulty int, teacherID int, comment string) error {
	_, err := r.db.Exec(ctx, "INSERT INTO review (difficulty, teacherID, comment) VALUES ($1, $2, $3)", difficulty, teacherID, comment)
	if err != nil {
		return err
	}
	return nil
}
