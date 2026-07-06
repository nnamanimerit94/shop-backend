package handlers

import (
	"errors"
	"fmt"
	"math/rand"
	"net/http"

	"shopbackend/config"
	"shopbackend/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CheckoutItemInput struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,gt=0"`
}

type CheckoutInput struct {
	Items         []CheckoutItemInput `json:"items" binding:"required,min=1"`
	PaymentMethod string              `json:"payment_method" binding:"required,oneof=cash transfer credit"`
}

func generateReferenceCode() string {
	return fmt.Sprintf("ORD-%04d", rand.Intn(9000)+1000)
}

// Checkout is the core of the whole system: it validates stock, decrements
// it atomically inside a DB transaction (so two buyers can't oversell the
// same item), snapshots prices, and — depending on payment method — either
// marks the order pending review (transfer), owing (credit), or paid (cash,
// confirmed by you in person).
func Checkout(c *gin.Context) {
	userIDVal, _ := c.Get("user_id")
	userID := userIDVal.(uint)

	var input CheckoutInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var createdOrder models.Order

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		var total float64
		var orderItems []models.OrderItem

		for _, item := range input.Items {
			var product models.Product
			// Lock the row for update so concurrent checkouts can't both
			// read the same stock count before either one decrements it.
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				First(&product, item.ProductID).Error; err != nil {
				return fmt.Errorf("product %d not found", item.ProductID)
			}

			if !product.IsActive {
				return fmt.Errorf("%s is currently unavailable", product.Name)
			}
			if product.QuantityInStock < item.Quantity {
				return fmt.Errorf("not enough stock for %s (only %d left)", product.Name, product.QuantityInStock)
			}

			product.QuantityInStock -= item.Quantity
			if err := tx.Save(&product).Error; err != nil {
				return err
			}

			lineTotal := product.PricePerUnit * float64(item.Quantity)
			total += lineTotal

			orderItems = append(orderItems, models.OrderItem{
				ProductID:           product.ID,
				Quantity:            item.Quantity,
				UnitPriceAtPurchase: product.PricePerUnit,
			})
		}

		var status models.OrderStatus
		switch models.PaymentMethod(input.PaymentMethod) {
		case models.PaymentTransfer:
			status = models.StatusPendingReview
		case models.PaymentCredit:
			status = models.StatusOwing
		default: // cash
			status = models.StatusPendingReview // owner confirms in person, same review queue
		}

		order := models.Order{
			UserID:        userID,
			ReferenceCode: generateReferenceCode(),
			PaymentMethod: models.PaymentMethod(input.PaymentMethod),
			Status:        status,
			TotalAmount:   total,
			Items:         orderItems,
		}

		if err := tx.Create(&order).Error; err != nil {
			return err
		}

		if models.PaymentMethod(input.PaymentMethod) == models.PaymentCredit {
			ledgerEntry := models.CreditLedger{
				UserID:  userID,
				OrderID: order.ID,
				Amount:  total,
			}
			if err := tx.Create(&ledgerEntry).Error; err != nil {
				return err
			}
			if err := tx.Model(&models.User{}).Where("id = ?", userID).
				Update("credit_owed", gorm.Expr("credit_owed + ?", total)).Error; err != nil {
				return err
			}
		}

		createdOrder = order
		return nil
	})

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.DB.Preload("Items.Product").First(&createdOrder, createdOrder.ID)
	c.JSON(http.StatusCreated, createdOrder)
}

// MyOrders is the buyer's own order history — full purchase list, including
// credit and pending items. Ownership is enforced via user_id from the
// token, never from a URL parameter.
func MyOrders(c *gin.Context) {
	userIDVal, _ := c.Get("user_id")
	userID := userIDVal.(uint)

	var orders []models.Order
	if err := config.DB.Preload("Items.Product").
		Where("user_id = ?", userID).
		Order("created_at desc").
		Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch orders"})
		return
	}
	c.JSON(http.StatusOK, orders)
}

// MyCreditSummary shows the buyer exactly what they owe and the history
// behind it — this is the "track total amount bought on credit" feature.
func MyCreditSummary(c *gin.Context) {
	userIDVal, _ := c.Get("user_id")
	userID := userIDVal.(uint)

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": errors.New("user not found").Error()})
		return
	}

	var ledger []models.CreditLedger
	config.DB.Where("user_id = ?", userID).Order("created_at desc").Find(&ledger)

	c.JSON(http.StatusOK, gin.H{
		"total_owed": user.CreditOwed,
		"history":    ledger,
	})
}
