package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"tiger-ratings/internal"
)

type Teacher struct {
	Id      int      `json:"id"`
	Name    string   `json:"name"`
	Courses []string `json:"courses"`
}

type Review struct {
	Id         int    `json:"id"`
	TeacherId  int    `json:"tId"`
	Difficulty int    `json:"difficulty"`
	Comment    string `json:"comment"`
}

func main() {
	dbpool, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		fmt.Printf("Failed to connect to databse: %s\n", err)
	}
	defer dbpool.Close()

}
