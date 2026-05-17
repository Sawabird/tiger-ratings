package models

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
