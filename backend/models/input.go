package models

type Input struct {
	Id    int    `json:"id"`
	Email string `json:"email"`
	Fraud bool   `json:"fraud"`
}
