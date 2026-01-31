package main 
import "github.com/gin-gonic/gin"
func main() { 
    r := gin.Default() 
    r.GET("/cat.jpg",func(c *gin.Context) {
		c.File("cat.jpg")
	})
    r.Run() 
} 
