package controller

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/delta/arcadia-backend-v2/database"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/delta/arcadia-backend-v2/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type GetProfileResponse struct {
	ID            uint   `json:"id"`
	Username      string `json:"username"`
	Name          string `json:"name"`
	Email         string `json:"email"`
	College       string `json:"college"`
	Contact       string `json:"contact"`
	Trophies      uint   `json:"trophies"`
	XP            uint   `json:"xp"`
	Coins         uint   `json:"coins"`
	CharacterURL  string `json:"characterURL"`
	LastLogin     string `json:"lastLogin"`
	IsFirstLogin  bool   `json:"isFirstLogin"`
	CurrentDeckId uint   `json:"currentDeckId"`
}

type UpdateProfileRequest struct {
	IntendedUpdate string `json:"intendedUpdate" form:"intendedUpdate" binding:"required"`
	NewValue       string `json:"newValue" form:"newValue" binding:"required"`
}

type UpdateProfileResponse struct {
	IntendedUpdate string `json:"intendedUpdate"`
	UpdatedValue   string `json:"newValue"`
}

type IntendedUpdateType string

const (
	Name    IntendedUpdateType = "name"
	College IntendedUpdateType = "college"
	Contact IntendedUpdateType = "contact"
	Avatar  IntendedUpdateType = "avatar"
)

type Response struct {
	Message string `json:"message"`
}

func GetProfileGET(c *gin.Context) {
	userID := c.GetUint("userID")

	db := database.GetDB()

	var user model.User

	log := utils.GetControllerLogger("/user/profile [GET]")

	if err := db.Preload("Avatar").First(&user, userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			log.WithContext(c.Request.Context()).Info("User not found:", err)
			helper.SendError(c, http.StatusForbidden, "User not found")
		} else {
			log.WithContext(c.Request.Context()).Info("Error in getting user profile:", err)
			helper.SendError(c, http.StatusInternalServerError, "Error in getting user profile")
		}
		return
	}

	if !user.FormFilled {
		log.WithContext(c.Request.Context()).Debug("Profile form not filled for user")
		resp := Response{
			Message: "Form not filled",
		}
		helper.SendResponse(c, http.StatusBadRequest, resp)
		return
	}

	res := GetProfileResponse{
		ID:            user.ID,
		Username:      user.Username,
		Name:          user.Name,
		Email:         user.Email,
		College:       user.College,
		Contact:       user.Contact,
		Trophies:      user.Trophies,
		XP:            user.XP,
		Coins:         user.Coins,
		CharacterURL:  user.Avatar.ImageLink,
		LastLogin:     user.LastLogin,
		IsFirstLogin:  user.IsFirstLogin,
		CurrentDeckId: user.CurrentDeckID,
	}

	helper.SendResponse(c, http.StatusOK, res)
}

func UpdateUserProfilePATCH(c *gin.Context) {
	userID := c.GetUint("userID")

	var req UpdateProfileRequest

	log := utils.GetControllerLogger("/user/profile/update [PATCH]")

	if err := c.Bind(&req); err != nil {
		log.WithContext(c.Request.Context()).Debug("Binding Error:", err)
		helper.SendError(c, http.StatusBadRequest, "Error")
		return
	}

	db := database.GetDB()

	var user model.User

	if err := db.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.SendError(c, http.StatusNotFound, "User not found")
			return
		}

		log.WithContext(c.Request.Context()).Errorf("DB error fetching user %d: %v", userID, err)
		helper.SendError(c, http.StatusInternalServerError, "Internal server error")
		return
	}

	switch req.IntendedUpdate {
	case "name":
		user.Name = req.NewValue
	case "college":
		user.College = req.NewValue
	case "contact":
		user.Contact = req.NewValue
	case "avatar":
		parsedCharID, err := strconv.ParseUint(req.NewValue, 10, 32)
		if err != nil {
			log.WithContext(c.Request.Context()).Debug("Invalid intended update:", err)
			helper.SendError(c, http.StatusBadRequest, "Invalid intended update")
			return
		}

		avatarID := uint(parsedCharID)

		if err := db.First(&model.Avatar{}, avatarID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				log.WithContext(c.Request.Context()).Debug("Invalid AvatarID:", err)
				helper.SendError(c, http.StatusBadRequest, "Invalid AvatarID")
			} else {
				log.WithContext(c.Request.Context()).Error("Error in getting avatar:", err)
				helper.SendError(c, http.StatusInternalServerError, "Error in updating user profile")
			}
			return
		}

		user.AvatarID = avatarID
	default:
		helper.SendError(c, http.StatusBadRequest, "Invalid intended update")
		return
	}

	var res UpdateProfileResponse

	if req.IntendedUpdate == "avatar" {
		if err := db.Save(&user).Error; err != nil {
			log.WithContext(c.Request.Context()).Error("Error in updating user profile:", err)
			helper.SendError(c, http.StatusInternalServerError, "Error in updating user profile")
			return
		}

		var url string

		if err := db.Model(&user.Avatar).Select("image_link").
			Where("id = ?", user.AvatarID).Scan(&url).Error; err != nil {
			log.WithContext(c.Request.Context()).Error("Error in getting image_link:", err)
			helper.SendError(c, http.StatusInternalServerError, "Error in updating user profile")
			return
		}

		res = UpdateProfileResponse{
			IntendedUpdate: req.IntendedUpdate,
			UpdatedValue:   url,
		}

	} else {
		if err := db.Save(&user).Error; err != nil {
			log.WithContext(c.Request.Context()).Error("Error in updating user:", err)
			helper.SendError(c, http.StatusInternalServerError, "Error in updating user profile")
			return
		}

		res = UpdateProfileResponse{
			IntendedUpdate: req.IntendedUpdate,
			UpdatedValue:   req.NewValue,
		}
	}

	helper.SendResponse(c, http.StatusOK, res)
}
