package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"tiger-ratings/database"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	print(os.Getenv("DATABASE_URL"))
	dbpool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		fmt.Printf("Failed to connect to databse: %s\n", err)
	}
	defer dbpool.Close()

	repo := database.NewRatingRepo(dbpool)
	// handler := handlers.NewRatingHandler(repo)

	teach, err := repo.GetTeacherByID(context.Background(), 1)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\n%+v", teach)
}
