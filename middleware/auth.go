package middleware

import (
	"github.com/gin-gonic/gin"
	 "gin-trial/models"
	
)
func CheckUsername (c *gin.Context) {
    var CurrentUserData models.User

	if err := c.ShouldBindJSON(&CurrentUserData); err != nil{
		c.AbortWithStatusJSON(403, gin.H{"message":"Invalid Data"})
		c.Abort()
		return
	}
  
    
	// checks for the user's username in the map
    if _, ok :=  models.Data[CurrentUserData.Username]; ok {
		c.AbortWithStatusJSON(403, gin.H{"message":"username already exist"})
		c.Abort()
		return
	}

	// set something into context
	c.Set("currentUserData", CurrentUserData)
    c.Next()
}

