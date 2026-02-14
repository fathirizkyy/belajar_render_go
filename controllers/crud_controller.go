package controllers

import (
	"golang123/config"
	"golang123/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CreateCrud godoc
// @Summary Create new crud
// @Description Create a new crud data
// @Tags Crud
// @Accept json
// @Produce json
// @Param crud body models.Crud true "Crud Data"
// @Success 200 {object} models.Crud
// @Router /crud [post]
func CreateCrud(c *gin.Context) {
	var crud models.Crud
	if err := c.ShouldBindJSON(&crud); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	config.DB.Create(&crud)
	c.JSON(http.StatusOK, crud)
}
// GetCruds godoc
// @Summary Get all cruds
// @Description Get list of all crud data
// @Tags Crud
// @Produce json
// @Success 200 {array} models.Crud
// @Router /crud [get]
func GetCruds(c *gin.Context) {
	var cruds []models.Crud
	config.DB.Find(&cruds)
	c.JSON(http.StatusOK, cruds)
}