package models

type Teacher struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}
type UpdateTeacherRequest struct {
	Name string `json:"name"`
}
type CreateTeacher struct {
	Name string `json:"name"`
}

var Teachers = []Teacher{
	{ID: 1, Name: "Rrahul"},
	{ID: 2, Name: "Aaman"},
	{ID: 3, Name: "Aalok"},
}
