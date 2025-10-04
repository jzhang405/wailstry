package main

import (
	"context"
	"log"

	"wailstry/services"
)

// App struct
type App struct {
	ctx         context.Context
	dbService   *services.DatabaseService
	authService *services.AuthService
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Initialize database service
	dbService, err := services.NewDatabaseService()
	if err != nil {
		log.Printf("Failed to initialize database: %v", err)
		return
	}
	a.dbService = dbService

	// Initialize auth service with JWT secret
	// In production, this should be a secure random string
	jwtSecret := "your-secret-key-change-in-production"
	a.authService = services.NewAuthService(dbService, jwtSecret)
}

// shutdown is called when the app is closing
func (a *App) shutdown(ctx context.Context) {
	if a.dbService != nil {
		a.dbService.Close()
	}
}

// RegisterUser handles user registration
func (a *App) RegisterUser(email string) map[string]interface{} {
	if a.authService == nil {
		return map[string]interface{}{
			"success": false,
			"error":   "Service not initialized",
		}
	}

	user, token, err := a.authService.RegisterUser(email)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		}
	}

	// In a real application, you would send the verification email here
	// For this demo, we'll return the token so it can be used for verification
	return map[string]interface{}{
		"success":     true,
		"user_id":     user.ID,
		"email":       user.Email,
		"verify_token": token, // In production, don't return this - send via email
	}
}

// VerifyEmail handles email verification
func (a *App) VerifyEmail(token string) map[string]interface{} {
	if a.authService == nil {
		return map[string]interface{}{
			"success": false,
			"error":   "Service not initialized",
		}
	}

	user, err := a.authService.VerifyEmail(token)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		}
	}

	// Generate JWT token for automatic login
	jwtToken, err := a.authService.GenerateJWT(user)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"error":   "Failed to generate login token",
		}
	}

	return map[string]interface{}{
		"success": true,
		"user": map[string]interface{}{
			"id":            user.ID,
			"email":         user.Email,
			"email_verified": user.EmailVerified,
		},
		"token": jwtToken,
	}
}

// ValidateToken validates JWT token and returns user info
func (a *App) ValidateToken(token string) map[string]interface{} {
	if a.authService == nil {
		return map[string]interface{}{
			"success": false,
			"error":   "Service not initialized",
		}
	}

	user, err := a.authService.ValidateJWT(token)
	if err != nil {
		return map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		}
	}

	return map[string]interface{}{
		"success": true,
		"user": map[string]interface{}{
			"id":            user.ID,
			"email":         user.Email,
			"email_verified": user.EmailVerified,
		},
	}
}
