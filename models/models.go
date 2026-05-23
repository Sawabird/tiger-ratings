package models

type Teacher struct {
	ID         int      `json:"id"`
	Name       string   `json:"name"`
	Department string   `json:"department"`
	Courses    []string `json:"courses"`
}

type Review struct {
	ID         int    `json:"id"`
	TeacherID  int    `json:"tId"`
	Difficulty int    `json:"difficulty"`
	Comment    string `json:"comment"`
}
