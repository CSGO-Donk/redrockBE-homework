package main 
import "github.com/gin-gonic/gin"

type Student struct{
	Name  string  `json:"name" binding:"required"`  
	Score []float64 `json:"score" binding:"required"` 
}

func main() { 
    r := gin.Default()
	r.POST("/calculate_average", func(c *gin.Context) { 
	var bob Student
	if err:=c.ShouldBindJSON(&bob);err!=nil{
		c.JSON(400,gin.H{"error":err.Error()})
		return
	}
	var sum float64
	for _, s := range bob.Score {
		sum += s
	}
	average := sum / float64(len(bob.Score))
	c.JSON(200, gin.H{ 
		"average": average, 
    })
})
	
    r.Run() 
} 
