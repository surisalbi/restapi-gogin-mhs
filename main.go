package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/surisalbi/restapi-gogin-mhs/controllers"
	"github.com/surisalbi/restapi-gogin-mhs/models"
)

func main(){
	r := gin.Default()

	// MODEL
	db := models.SetupModels()

	r.Use(func(c *gin.Context)  {
		c.Set("db", db)
		c.Next()
	})

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"data":"Selamat datang"})
	})

	r.GET("/mahasiswa", controllers.View)
	r.POST("/mahasiswa", controllers.Insert)

	r.Run()
}