package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/surisalbi/restapi-gogin-mhs/models"
	"gorm.io/gorm"
)

type InsertMahasiswa struct {
	Nim string `json:"nim"`
	Nama string `json:"nama"`
}

func View(c *gin.Context){
	db := c.MustGet("db").(*gorm.DB)

	var mhs []models.Mahasiswa
	db.Find(&mhs)
	c.JSON(http.StatusOK, gin.H{"data":mhs})
}

func Insert(c *gin.Context){
	db := c.MustGet("db").(*gorm.DB)

	var dataInput InsertMahasiswa
	if err := c.ShouldBindJSON(&dataInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
		return
	}

	// PROSES INSERT
	mhs := models.Mahasiswa{
		Nim : dataInput.Nim,
		Nama : dataInput.Nama,
	}

	db.Create(&mhs)

	c.JSON(http.StatusOK, gin.H{
		"message":"Data berhasil ditambahkan",
		"data":mhs,
	})
}