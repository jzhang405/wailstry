package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"wailstry/models"
)

type AuthService struct {
	dbService *DatabaseService
	jwtSecret string
}

func NewAuthService(dbService *DatabaseService, jwtSecret string) *AuthService {
	return &AuthService{
		dbService: dbService,
		jwtSecret: jwtSecret,
	}
}

func (s *AuthService) ValidateEmail(email string) error {
	// Basic email format validation
	_, err := mail.ParseAddress(email)
	if err != nil {
		return errors.New("invalid email format")
	}

	// Additional regex validation for stricter email format
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return errors.New("invalid email format")
	}

	return nil
}

func (s *AuthService) RegisterUser(email string) (*models.User, string, error) {
	// Validate email format
	if err := s.ValidateEmail(email); err != nil {
		return nil, "", err
	}

	// Check if email already exists
	existingUser, err := s.dbService.GetUserByEmail(email)
	if err == nil && existingUser != nil {
		return nil, "", errors.New("email already registered")
	}

	// Create user
	user, err := s.dbService.CreateUser(email)
	if err != nil {
		return nil, "", err
	}

	// Generate verification token
	token, err := s.generateVerificationToken()
	if err != nil {
		return nil, "", err
	}

	// Set token expiration (24 hours)
	expiresAt := time.Now().Add(24 * time.Hour)
	
	// Save verification token
	err = s.dbService.CreateEmailVerification(user.ID, token, expiresAt)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

func (s *AuthService) VerifyEmail(token string) (*models.User, error) {
	// Get verification record
	verification, err := s.dbService.GetEmailVerificationByToken(token)
	if err != nil {
		return nil, errors.New("invalid or expired verification token")
	}

	// Check if token is expired
	if time.Now().After(verification.ExpiresAt) {
		// Clean up expired token
		s.dbService.DeleteEmailVerification(token)
		return nil, errors.New("verification token has expired")
	}

	// Get user
	user, err := s.dbService.GetUserByID(verification.UserID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	// Update user verification status
	err = s.dbService.UpdateUserVerification(user.ID, true)
	if err != nil {
		return nil, err
	}

	// Delete used verification token
	err = s.dbService.DeleteEmailVerification(token)
	if err != nil {
		// Log error but don't fail the verification
		fmt.Printf("Failed to delete verification token: %v\n", err)
	}

	return user, nil
}

func (s *AuthService) GenerateJWT(user *models.User) (string, error) {
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

func (s *AuthService) ValidateJWT(tokenString string) (*models.User, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		userID := int(claims["user_id"].(float64))
		return s.dbService.GetUserByID(userID)
	}

	return nil, errors.New("invalid token")
}

func (s *AuthService) generateVerificationToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}