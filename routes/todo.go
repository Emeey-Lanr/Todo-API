package routes
import (
	"github.com/gin-gonic/gin"
	"gin-trial/handlers"
)

func Todo (rg *gin.RouterGroup)*gin.RouterGroup {
	// returns a router group for all routes
     rg.POST("/create", handlers.Create)
	//  the id is the username to see all todo
	 rg.GET("/view/:id/", handlers.View)
	 rg.DELETE("/delete/:id", handlers.Delete)
	 rg.PUT("/edit/done", handlers.EditDone)
	return rg
}