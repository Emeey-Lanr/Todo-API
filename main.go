package main 

import (
	 "github.com/gin-gonic/gin" 
	"gin-trial/routes"
	

)

func main (){
	// Entry point for the gin
  r := gin.Default()
  
  routes.AuthRoutes(r)
  
  

// This has the server listening at 
  r.Run (":8080")
}