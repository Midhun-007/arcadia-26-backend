package controller

import (
	"math/rand"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/delta/arcadia-backend-v2/database"
	"github.com/delta/arcadia-backend-v2/server/core"
	helper "github.com/delta/arcadia-backend-v2/server/helper/general"
	deckHelper "github.com/delta/arcadia-backend-v2/server/helper/deck"
	"github.com/delta/arcadia-backend-v2/server/helper/user"
	"github.com/delta/arcadia-backend-v2/server/model"
	"github.com/delta/arcadia-backend-v2/utils"
)

type AuthUserRequest struct {
	Code         string `json:"code" binding:"required"`
	AuthType     string `json:"authType" binding:"required"`
	ReferralCode string `json:"referralCode"`
}

func AuthUserPOST(c *gin.Context) {
	var req AuthUserRequest

	log := utils.GetControllerLogger("api/user/auth [POST]")

	if err := c.ShouldBindJSON(&req); err != nil {
		log.WithContext(c.Request.Context()).Error("Invalid Request Error:", err)
		helper.SendError(c, http.StatusBadRequest, "Invalid Request")
		return
	}

	if req.Code == "" || (req.AuthType != "LOGIN" && req.AuthType != "SIGNUP") {
		helper.SendError(c, http.StatusBadRequest, "Invalid Request")
		return
	}

	token, err := user.GetOAuth2Token(req.Code)

	if err != nil {
		log.WithContext(c.Request.Context()).Error("Error in getting token:", err)
		helper.SendError(c, http.StatusInternalServerError, "Some error occurred, Refresh and Try Again")
		return
	}

	newUser, err := user.GetOAuth2User(token.AccessToken, token.IDToken)

	if err != nil {
		log.WithContext(c.Request.Context()).Error("Error in getting user:", err)
		helper.SendError(c, http.StatusInternalServerError, "Some error occurred, Refresh and Try Again")
		return
	}

	Name := newUser.Name
	Email := newUser.Email

	if len(Name) == 0 || len(Email) == 0 {
		log.WithContext(c.Request.Context()).Error("Invalid Name or Email")
		helper.SendError(
			c,
			http.StatusInternalServerError,
			"Unable to find User: ",
		)

		return
	}
	isLogin := false

	if req.AuthType == "LOGIN" {
		isLogin = true
	}

	db := database.GetDB()
	var userDetails model.User

	if err = db.Where("Email = ?", Email).First(&userDetails).Error; err != nil {
		//Case : When the Email is not present in the database
		if err == gorm.ErrRecordNotFound {

			// Sign up to proceed
			if isLogin {
				log.WithContext(c.Request.Context()).Error("User not found", err.Error())
				helper.SendError(c, http.StatusNotFound, "Please signup to continue")
				return
			}
			// If signup, permission granted
			userReg := model.User{
				Email: Email,
				Name:  Name,
			}

			if err := db.Create(&userReg).Error; err != nil {
				log.WithContext(c.Request.Context()).Error("Failed to create user:", err.Error())
				helper.SendError(
					c,
					http.StatusInternalServerError,
					"Unable to find User: "+err.Error(),
				)

				return
			}

			// Referral Code Processing
			if req.ReferralCode != "" {
				var referrer model.User
				if err := db.Where("referral_code = ?", req.ReferralCode).First(&referrer).Error; err == nil {
					// Referrer found, award coins
					log.WithContext(c.Request.Context()).Info("Joined by referral", "referrerID", referrer.ID)
					referrer.Coins += 500
					if err := db.Save(&referrer).Error; err != nil {
						log.WithContext(c.Request.Context()).Error("Failed to update referrer's coins:", err)

					} else {
						log.WithContext(c.Request.Context()).Info("Referrer's coins updated successfully", "referrerID", referrer.ID)
					}
				} else {
					log.WithContext(c.Request.Context()).Info("Invalid referral code provided", "referralCode", req.ReferralCode)
				}
			}

			jwtToken, err := user.GenerateToken(userReg.ID)

			if err != nil {
				log.WithContext(c.Request.Context()).Error("Token Not generated:", err)
				helper.SendError(
					c,
					http.StatusInternalServerError,
					"Unable to find User: "+err.Error(),
				)

				return
			}

			helper.SendResponse(c, http.StatusOK, jwtToken)
			return
		}

		log.WithContext(c.Request.Context()).Error("Error in finding User")
		helper.SendError(c, http.StatusInternalServerError, "Unknown Error occurred, Try Again")
		return
	}

	//Case User is present in DB
	if isLogin {
		statusCode := http.StatusOK

		//If form is not filled when state is login
		if !userDetails.FormFilled {
			statusCode = http.StatusForbidden
		}

		//if the form is fully filled, token is generated for login state
		jwtToken, err := user.GenerateToken(userDetails.ID)

		if err != nil {
			log.WithContext(c.Request.Context()).Error("Token Not generated:", err)
			helper.SendError(c, http.StatusInternalServerError, "Unknown Error occurred, Try Again")
			return
		}

		helper.SendResponse(c, statusCode, jwtToken)
		return
	}
	// if the user has fully filled the form when the state is signup
	if userDetails.FormFilled {
		log.WithContext(c.Request.Context()).Error("User already registered")
		helper.SendError(c, http.StatusConflict, "User already registered, Login to continue")
		return
	}
	// if the user has not filled the form when the state is signup
	jwtToken, err := user.GenerateToken(userDetails.ID)
	if err != nil {
		log.WithContext(c.Request.Context()).Error("Token Not generated:", err)
		helper.SendError(c, http.StatusInternalServerError, "Unknown Error occurred, Try Again")
		return
	}
	helper.SendResponse(c, http.StatusOK, jwtToken)
}

func EmailAuth(c *gin.Context) {
	type Request struct {
		Email string `json:"email" binding:"required"`
		Name  string `json:"name" binding:"required"`
		Username string `json:"username"`
	}
	var req Request

	log := utils.GetControllerLogger("api/user/webAuth [POST]")

	if err := c.ShouldBindJSON(&req); err != nil {
		log.WithContext(c.Request.Context()).Error("Invalid Request Error:", err)
		helper.SendError(c, http.StatusBadRequest, "Invalid Request")
		return
	}

	Name := req.Name
	Email := req.Email
	Username := req.Username

	if len(Name) == 0 || len(Email) == 0 {
		log.WithContext(c.Request.Context()).Error("Invalid Name or Email")
		helper.SendError(c, http.StatusInternalServerError, "Unable to find User")
		return
	}
	db := database.GetDB()
	var userDetails model.User

	if err := db.Where("Email = ?", Email).First(&userDetails).Error; err != nil {
		// Case : When the Email is not present in the database
		if err == gorm.ErrRecordNotFound {
			userDetails = model.User{
				Email: Email,
				Name:  Name,
				Username: Username,
			}

			if err := db.Create(&userDetails).Error; err != nil {
				log.WithContext(c.Request.Context()).Error("Failed to create user:", err)
				helper.SendError(c, http.StatusInternalServerError, "Unable to create user, Try Again")
				return
			}

			selectedDeck := core.StarterDecks[rand.Intn(len(core.StarterDecks))]

			deckID, err := deckHelper.CreateDeck(db, userDetails.ID, selectedDeck)
			if err != nil {
				log.WithContext(c.Request.Context()).Error("Error Creating Deck Cards : ", err.Error())
				db.Rollback()
				helper.SendError(c, http.StatusInternalServerError, "Error in Creating Deck Cards")
				return
			}
			userDetails.CurrentDeckID = deckID
			if err := db.Model(&userDetails).Update("current_deck_id", deckID).Error; err != nil {
				log.WithContext(c.Request.Context()).Error("Failed to create user:", err)
				helper.SendError(c, http.StatusInternalServerError, "Unable to add Deck ID")
				return
			}
		}
		jwtToken, err := user.GenerateToken(userDetails.ID)
		if err != nil {
			log.WithContext(c.Request.Context()).Error("Token Not generated:", err)
			helper.SendError(c, http.StatusInternalServerError, "Unknown Error occurred, Try Again")
			return
		}

		helper.SendResponse(c, http.StatusOK, jwtToken)
		return
	} else {
		statusCode := http.StatusOK
		jwtToken, err := user.GenerateToken(userDetails.ID)

		if err != nil {
			log.WithContext(c.Request.Context()).Error("Token Not generated:", err)
			helper.SendError(c, http.StatusInternalServerError, "Unknown Error occurred, Try Again")
			return
		}

		helper.SendResponse(c, statusCode, jwtToken)
		return
	}
}
