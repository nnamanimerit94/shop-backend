package handlers

import (
	"net/http"
	"strconv"
	"time"

	"shopbackend/config"
	"shopbackend/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// PendingOrders lists every transfer/cash order awaiting your confirmation —
// this is the review queue from the payment lifecycle diagram.
func PendingOrders(c *gin.Context) {
	var orders []models.Order
	config.DB.Preload("Items.Product").
		Where("status = ?", models.StatusPendingReview).
		Order("created_at asc").
		Find(&orders)
	c.JSON(http.StatusOK, orders)
}

// ConfirmPayment flips a pending order to paid (green).
func ConfirmPayment(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}
	var order models.Order
	if err := config.DB.First(&order, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}
	order.Status = models.StatusPaid
	config.DB.Save(&order)
	c.JSON(http.StatusOK, order)
}

// RejectPayment flips a pending order to rejected — the screenshot/reference
// code didn't match what came into your account.
func RejectPayment(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}
	var order models.Order
	if err := config.DB.First(&order, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}
	order.Status = models.StatusRejected
	config.DB.Save(&order)
	c.JSON(http.StatusOK, order)
}

type SettleCreditInput struct {
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

// SettleCredit records a repayment against a buyer's credit balance.
// Supports partial repayment — amount doesn't have to clear the full balance.
func SettleCredit(c *gin.Context) {
	userID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	var input SettleCreditInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = config.DB.Transaction(func(tx *gorm.DB) error {
		entry := models.CreditLedger{
			UserID:    uint(userID),
			OrderID:   0, // 0 signals a repayment, not tied to one order
			Amount:    -input.Amount,
			IsSettled: true,
		}
		if err := tx.Create(&entry).Error; err != nil {
			return err
		}
		return tx.Model(&models.User{}).Where("id = ?", userID).
			Update("credit_owed", gorm.Expr("credit_owed - ?", input.Amount)).Error
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not record repayment"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "repayment recorded"})
}

// AllUsers gives you the full buyer list with what each one owes —
// this is your "see everything" view.
func AllUsers(c *gin.Context) {
	var users []models.User
	config.DB.Where("role = ?", models.RoleBuyer).Find(&users)
	c.JSON(http.StatusOK, gin.H{
		"total_signed_up": len(users),
		"users":           users,
	})
}

// UserDetail shows one buyer's full order history and credit ledger —
// exactly what they've bought and what they owe.
func UserDetail(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	var orders []models.Order
	config.DB.Preload("Items.Product").Where("user_id = ?", id).
		Order("created_at desc").Find(&orders)

	var ledger []models.CreditLedger
	config.DB.Where("user_id = ?", id).Order("created_at desc").Find(&ledger)

	c.JSON(http.StatusOK, gin.H{
		"user":          user,
		"orders":        orders,
		"credit_ledger": ledger,
	})
}

type RankedBuyer struct {
	UserID uint    `json:"user_id"`
	Name   string  `json:"name"`
	Phone  string  `json:"phone"`
	Total  float64 `json:"total_spent"`
}

// WeeklyRanking ranks buyers by total spend in the last 7 days — the
// "highest purchasing user" leaderboard, visible only to you.
func WeeklyRanking(c *gin.Context) {
	weekAgo := time.Now().AddDate(0, 0, -7)

	var results []RankedBuyer
	config.DB.Table("orders").
		Select("orders.user_id, users.name, users.phone, SUM(orders.total_amount) as total").
		Joins("JOIN users ON users.id = orders.user_id").
		Where("orders.created_at >= ? AND orders.status != ?", weekAgo, models.StatusRejected).
		Group("orders.user_id, users.name, users.phone").
		Order("total desc").
		Scan(&results)

	c.JSON(http.StatusOK, results)
}
