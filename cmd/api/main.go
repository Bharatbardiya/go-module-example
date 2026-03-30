package main

import (
	"net/http"
	"os"
	"strconv"

	"github.com/bharatbardiya/go-module-example/app/models"
	"github.com/gin-gonic/gin"
	"github.com/olekukonko/tablewriter"
)

func main() {
	var user models.User = models.User{
		"Bharat Bardiya",
		"bharat@google.com",
		25,
	}
	data := [][]string{
		{"Name", "Email", "Age"},
		{user.Name, user.Email, strconv.Itoa(user.Age)},
	}

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Name", "Email", "Age"})
	table.AppendBulk(data[1:])

	table.Render()

	router := gin.Default()

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
			"user":    user,
		})
	})

	router.Run(":3000")
}
