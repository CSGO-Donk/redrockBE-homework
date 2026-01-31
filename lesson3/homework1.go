package main 
import "github.com/gin-gonic/gin"
func main() { 
    r := gin.Default() 
    r.GET("/talk",ping) 
    r.Run() 
} 
func ping (c *gin.Context){ 
	msg:=c.Query("msg")
	if msg=="ping"{
    	c.JSON(200,gin.H{ 
		"data": "pong", 
    	}) 
	}else if msg=="helloserver"{
		c.JSON(200,gin.H{ 
		"data": "helloclient", 
    	})
	}
}