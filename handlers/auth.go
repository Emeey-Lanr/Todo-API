package handlers

import (
	"fmt"
	"gin-trial/models"

	"github.com/gin-gonic/gin"
)

// we store user data a struct whose key is going to be user's username




func Signup (c *gin.Context){ 

	// check if the info passed from the middlware exist
	 info, exist := c.Get("currentUserData"); 
	if !exist {
		c.AbortWithStatusJSON(404, gin.H{"message":"an error occured"})
		return
	}
   
	currentUserInfo := info.(models.User)//we to check the data type of the info
 
// if a map is nil is still returns 0
  if len(models.Data) == 0 {
	models.Data = make(map[string]models.User)
  }
  
// save the data to the global map, which serves as our db
  models.Data[currentUserInfo.Username] = currentUserInfo


// set cookies to be accessed by every route
c.SetCookie(currentUserInfo.Username, currentUserInfo.Username, 3600, "/", "", false, true)
c.JSON(200, gin.H{"message":"Registration successfull"})	

}


func Signin (c *gin.Context){
	// if current user data doest exit we quit the func
 userData, exist := c.Get("currentUserData")

if !exist {
	c.AbortWithStatusJSON(404, gin.H{"message":""})
	return
}
// validate data type to access data
userDataValidation := userData.(models.User)

c.SetCookie(userDataValidation.Username, userDataValidation.Username, 3600, "/", "", false, true)
c.JSON(200, gin.H{"message":"Login Successfull"})

}

func Authorisation (c *gin.Context){
	// get username from the url id
	userId := c.Param("id")
	
	// find if the username exist in the cookie
	cookies, err := c.Cookie(userId)
	
	// if it doesn't send them an error
	if err != nil{
		c.AbortWithStatusJSON(404, gin.H{"message":"Unauthorised access"})
		return
	}
 
// send userid which is user's username
 message :=	fmt.Sprintf("welcome %s", cookies)
c.JSON(200, gin.H{"message":message, "userId": cookies})
	
}