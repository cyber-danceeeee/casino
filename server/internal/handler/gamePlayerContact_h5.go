package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-dev-frame/sponge/pkg/gin/response"
	"gorm.io/gorm"

	"casino/internal/database"
	"casino/internal/model"
	"casino/internal/playercontact"
)

func playerContactPayload(user model.GameUsers) gin.H {
	phone, ok := playercontact.InternationalPhone(user.PhoneCountryCode, user.Phone)
	if !ok {
		phone = ""
	}
	return gin.H{"email": user.Email, "phone": phone, "phoneComplete": ok}
}
func (h *gameUsersHandler) GetPlayerContact(c *gin.Context) {
	servePlayerContact(c, database.GetDB(), false)
}
func (h *gameUsersHandler) SavePlayerContact(c *gin.Context) {
	servePlayerContact(c, database.GetDB(), true)
}
func savePlayerEmail(db *gorm.DB, user model.GameUsers, email string) (model.GameUsers, error) {
	normalized, ok := playercontact.Email(email)
	if !ok {
		return user, errPlayerEmailInvalid
	}
	err := db.Model(&model.GameUsers{}).Where("id=? AND site_id=? AND deleted_at IS NULL", user.ID, user.SiteID).Update("email", normalized).Error
	if err == nil {
		user.Email = normalized
	}
	return user, err
}

var errPlayerEmailInvalid = errors.New("Please enter a valid email address.")

func servePlayerContact(c *gin.Context, db *gorm.DB, save bool) {
	c.Header("Cache-Control", "private, no-store")
	db = db.WithContext(c.Request.Context())
	user, _, ok := h5AuthenticatedUser(db, c)
	if !ok {
		h5Error(c, http.StatusUnauthorized, "authentication required")
		return
	}
	if !save {
		response.Success(c, playerContactPayload(user))
		return
	}
	var input struct {
		Email string `json:"email"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		h5Error(c, http.StatusBadRequest, "invalid request")
		return
	}
	updated, err := savePlayerEmail(db, user, input.Email)
	if err == errPlayerEmailInvalid {
		h5Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		h5Error(c, http.StatusInternalServerError, "Unable to save your email. Please try again.")
		return
	}
	response.Success(c, playerContactPayload(updated))
}
