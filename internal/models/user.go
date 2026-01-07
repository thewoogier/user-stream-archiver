package models

type RandomUserResponse struct {
	Results []User `json:"results"`
}

type User struct {
	Gender string   `json:"gender"`
	Name   UserName `json:"name"`
	Location Location `json:"location"`
	Email    string   `json:"email"`
}

type UserName struct {
	Title string `json:"title"`
	First string `json:"first"`
	Last  string `json:"last"`
}

type Location struct {
	City    string `json:"city"`
	State   string `json:"state"`
	Country string `json:"country"`
}
