package models

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"passord"`
	Role     string `json:"role"`
}

var Users = []User{
	{
		ID:       1,
		Username: "rahul",
		Password: "1111",
		Role:     "teacher",
	},
	{
		ID:       2,
		Username: "alok",
		Password: "2222",
		Role:     "student",
	},
	{
		ID:       3,
		Username: "aman",
		Password: "3333",
		Role:     "principal",
	},
}

type Student struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}
type UpdateStudentRequest struct {
	Name string `json:"name"`
}
type CreateStudent struct {
	Name string `json:"name"`
}

var Students = []Student{
	{ID: 1, Name: "Rahul"},
	{ID: 2, Name: "Aman"},
	{ID: 3, Name: "Alok"},
}
