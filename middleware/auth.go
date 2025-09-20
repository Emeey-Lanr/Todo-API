package middleware

import (
	"github.com/gin-gonic/gin"
	 "gin-trial/models"
	
)

// our db map{userName:{username:value, passkey:value}}
func CheckUsername (c *gin.Context) {
    var CurrentUserData models.User

	if err := c.ShouldBindJSON(&CurrentUserData); err != nil{
		c.AbortWithStatusJSON(400, gin.H{"message":"Invalid Data"})
		c.Abort()
		return
	}
  
    
	// checks for the user's username in the map
    if _, ok :=  models.Data[CurrentUserData.Username]; ok {
		c.AbortWithStatusJSON(400, gin.H{"message":"username already exist"})
		c.Abort()
		return
	}

	// set something into context
	c.Set("currentUserData", CurrentUserData)
    c.Next()
}


func SignInAuth (c *gin.Context){
   var user models.User

   if err := c.ShouldBindJSON(&user); err != nil {
	c.AbortWithStatusJSON(400, gin.H{"message":"Invalid Data"})
	c.Abort()
	return
   }

//    find user first in our central map db

   userInfo, ok := models.Data[user.Username];

   // check if user exist
   if !ok {
       c.AbortWithStatusJSON(404, gin.H{"message":"Invalid Username"})
	   c.Abort()
	   return
  } 

  //if they do, compare the incoming password with the data found
  if user.PassKey != userInfo.PassKey {
	c.AbortWithStatusJSON(404, gin.H{"message":"Invalid Password"})
	c.Abort()
	return
  }

  //set userdata into context
  c.Set("currentUserData", userInfo)
  c.Next()

}
