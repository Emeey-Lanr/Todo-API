package helper

import (
	"strconv"
	"gin-trial/models"
)
func ValidId (valid *bool, username string, todoId string)  {
	// loop throgh all todo and check ifthe usename and id are the same
  for i := 0; i < len(models.AllUserTodos); i++{
   if models.AllUserTodos[i].UserId == username && strconv.Itoa(models.AllUserTodos[i].Id) == todoId {
	*valid = true
	return
   }
  }
 *valid = false
} 