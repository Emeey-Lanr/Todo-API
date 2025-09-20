package routes
import (
	"github.com/gin-gonic/gin"
	"gin-trial/handlers"
)

func Todo (rg *gin.RouterGroup)*gin.RouterGroup {
	// returns a router group for all routes
     rg.POST("/create", handlers.Create)
	return rg
}