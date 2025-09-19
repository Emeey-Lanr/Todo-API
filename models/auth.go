package models



type User struct {
	Username string `json:"username"`
	PassKey int `json:"passkey"`
}

 var  Data  map[string]User


