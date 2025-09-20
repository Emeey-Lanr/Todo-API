package handlers

import (
	"gin-trial/models"
	"time"

	"github.com/gin-gonic/gin"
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

models.AllUserTodos = append(models.AllUserTodos, todo)	

c.JSON(200, todo)

}