package models


type TodoOne struct {
	UserId   string `json:"userid"`
	TaskName string `json:"taskname"`
}

type TodoTwo struct {
	UserId   string `json:"userid"`
	Id       int  `json:"id"`
	TaskName string `json:"taskname"`
	Time     string  `json:"time"`
	Finished bool  `json:"finished"`
}

var AllUserTodos []TodoTwo

type EditData struct { 
	Username string `json:"username"`
	Data bool `json:"data"`
	Id int `json:"id"`
}