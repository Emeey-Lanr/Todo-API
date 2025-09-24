package handlers

import (
	"gin-trial/models"
	"strconv"
	"time"
	"gin-trial/helper"
	"github.com/gin-gonic/gin"
	"fmt"
)


func Create (c *gin.Context){
 var todoData models.TodoOne

 if err := c.ShouldBindJSON(&todoData); err != nil{
  c.AbortWithStatusJSON(400, gin.H{"message":"Invalid data"})
return
}

// check for the user's cookie with the userid 
cookie, err := c.Cookie(todoData.UserId)
if err != nil {
    c.AbortWithStatusJSON(400, gin.H{"message":"Cannot Create, Invalid Id"})
return
}

todo := models.TodoTwo{UserId: cookie,
	 Id: len(models.AllUserTodos) + 1,
	 TaskName: todoData.TaskName,
	 Time: time.Now().Format("2006-01-02 14:04:05"),
	 Finished: false,
	}

	// append the todo into the universal db
models.AllUserTodos = append(models.AllUserTodos, todo)	

c.JSON(200, todo)

}

// i'm repeating checking cookie to cement it in my brain
// would have created an helper fucntion to do that
// after i'm done, if create a helper function for that
func View (c *gin.Context){
	var userTodos []models.TodoTwo

// get the userid(username) from the params
 id := c.Param("id")
 
// look for it in the cookie
 username, err := c.Cookie(id)

 if err != nil{
    c.AbortWithStatusJSON(404, gin.H{"message":"You don't have an acess to view todos"})
	return
 }

 // search for user's todos then append it to an empty box
 for i := 0; i < len(models.AllUserTodos); i++{
	if models.AllUserTodos[i].UserId == username{
     userTodos = append(userTodos, models.AllUserTodos[i])
	}
 }

 c.JSON(200, userTodos) 


}

func Delete (c *gin.Context){
	
	// the id is your username
	id := c.Param("id");

	// the passkey is your password
	passkey := c.Query("passkey")
	todoId := c.Query("todoid")

	println(passkey)
	if passkey == "" {
      c.AbortWithStatusJSON(404, gin.H{"message":"You don't have any access to delete this todo"})
	return
	}

	 
    username, err := c.Cookie(id)

	if err != nil {
      c.AbortWithStatusJSON(404, gin.H{"message":"You don't have any access to delete this todo"})
	return
	}

//  check if user exists
	userData, exist := models.Data[username]
	if !exist {
		  c.AbortWithStatusJSON(404, gin.H{"message":"User doesn't exist"})
	return
	}

	// compare password 
   if strconv.Itoa(userData.PassKey) != passkey {
	  c.AbortWithStatusJSON(404, gin.H{"message":"Invalid access passkey"})
	return
   }


//before you delete, they user may use a wrong id, ensure the id matches with username
var validId bool

 helper.ValidId(&validId, username, todoId)

//  if the it's false then the id with the username don't match
 if !validId {
	c.AbortWithStatusJSON(400, gin.H{"message":"Invalid Id"})
	return
 }

//  conver todoId to string
 intTodoId, err := strconv.Atoi(todoId)
if err != nil{
	c.AbortWithStatusJSON(400, gin.H{"message":"An error occured"})
	return
}
 
models.AllUserTodos = append(models.AllUserTodos[:intTodoId -1], models.AllUserTodos[intTodoId:]...)



fmt.Println(models.AllUserTodos, "wentin you delete")//check if the data has been deleted
c.JSON(200, gin.H{"message":"deleted successfully"})
}


func EditDone (c *gin.Context){
	var editData models.EditData
    var valId bool
	if err := c.ShouldBindJSON(&editData); err != nil{
		c.AbortWithStatusJSON(400, gin.H{"message":"Invalid data entry"})
		return
	}
	
	// check if user exist inside cookies
	_, err := c.Cookie(editData.Username)
	if err != nil{
		c.AbortWithStatusJSON(400, gin.H{"message":"An error occured"})
	}
    
	// validate the user id
	helper.ValidId(&valId, editData.Username, strconv.Itoa(editData.Id))

	if !valId {
		c.AbortWithStatusJSON(404, gin.H{"message":"Invalid Data"})
		return
	} 
	
	models.AllUserTodos[editData.Id - 1].Finished = true
	
	c.JSON(200, gin.H{"message":"Edit done successfully", "data":models.AllUserTodos[editData.Id - 1]})
}