package handlers

import (
	"net/http"

	"shopbackend/config"
	"shopbackend/models"

	"github.com/gin-gonic/gin"
)

// GetSettings is public — buyers need to see the account number at checkout
// when paying by transfer. There is only ever one settings row.
func GetSettings(c *gin.Context) {
	var settings models.Settings
	if err := config.DB.First(&settings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "settings not found"})
		return
	}
	c.JSON(http.StatusOK, settings)
}

type UpdateSettingsInput struct {
	BankName      string `json:"bank_name" binding:"required"`
	AccountNumber string `json:"account_number" binding:"required"`
	AccountName   string `json:"account_name" binding:"required"`
}

// UpdateSettings is owner-only (see routes.go). This is the one and only
// place the payout account number can ever be changed — no buyer-facing
// route touches this table.
func UpdateSettings(c *gin.Context) {
	var input UpdateSettingsInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var settings models.Settings
	if err := config.DB.First(&settings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "settings not found"})
		return
	}

	settings.BankName = input.BankName
	settings.AccountNumber = input.AccountNumber
	settings.AccountName = input.AccountName

	if err := config.DB.Save(&settings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update settings"})
		return
	}
	c.JSON(http.StatusOK, settings)
}
