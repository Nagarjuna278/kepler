package users

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/Nagarjuna278/kepler/database"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var jwtSecret = []byte("mysecretkey") // keep this safe!

func GenerateJWT(userID int, username string) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"exp":      time.Now().Add(time.Hour * 1).Unix(), // expires in 1 hour
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func hash(password string) ([]byte, error) {
	newpassword, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	if err != nil {
		return []byte{}, err
	}
	return newpassword, nil
}

func (h *userHandler) createUser(c echo.Context) error {
	fmt.Println("inside createUser")
	var user database.User
	if err := c.Bind(&user); err != nil {
		log.Fatal(err.Error())
	}
	if user.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "name is a required field")
	}
	fmt.Println("userdata", user)
	hashedPassword, err := hash(user.Password)
	if err != nil {
		fmt.Println("password hash err")
	}
	newuser := database.User{
		Name:     user.Name,
		Email:    user.Email,
		Password: string(hashedPassword),
	}
	if err := h.DB.Create(&newuser).Error; err != nil {
		log.Printf("Database creation error: %v", err)
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to create user"})
	}
	return c.Redirect(200, "users/signin")
}

func (h *userHandler) loginUser(c echo.Context) error {
	var user database.User
	if err := c.Bind(&user); err != nil {
		log.Fatal(err.Error())
	}
	if user.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "name is a required field")
	}

	var fetchUser database.User

	result := h.DB.Find(&fetchUser, "email = ?", user.Email)

	if result.Error != nil {
		// gorm.ErrRecordNotFound is the error returned when no record is found
		if result.Error == gorm.ErrRecordNotFound {
			return c.JSON(http.StatusUnauthorized, echo.Map{"error": "Invalid email or password"})
		}
		// Log other database errors for debugging
		log.Printf("Database query error: %v", result.Error)
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "An internal server error occurred"})
	}

	hashedpassword, _ := hash(user.Password)

	err := bcrypt.CompareHashAndPassword(hashedpassword, []byte(user.Password))
	if err != nil {
		return c.JSON(http.StatusUnauthorized, echo.Map{"error": "Invalid email or password"})
	}

	token, err := GenerateJWT(1, user.Name) // 1 = example userID
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "could not generate token"})
	}

	// Return token to client
	return c.JSON(http.StatusOK, echo.Map{
		"token": token,
	})
}

func JWTAuthMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Skip /users path
		if strings.HasPrefix(c.Path(), "/users") {
			return next(c)
		}

		// Extract token from Authorization header
		authHeader := c.Request().Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			return c.JSON(http.StatusUnauthorized, echo.Map{"error": "missing token"})
		}
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		// Parse & validate JWT
		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			// Ensure it's signed with HMAC
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, echo.ErrUnauthorized
			}
			return jwtSecret, nil
		})
		if err != nil || !token.Valid {
			return c.JSON(http.StatusUnauthorized, echo.Map{"error": "invalid token"})
		}

		// ✅ Token valid → redirect to /users
		return next(c)
	}
}
