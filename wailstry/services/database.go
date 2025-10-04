package services

import (
	"database/sql"
	"time"

	"wailstry/models"

	_ "github.com/mattn/go-sqlite3"
)

type DatabaseService struct {
	db *sql.DB
}

func NewDatabaseService() (*DatabaseService, error) {
	db, err := sql.Open("sqlite3", "./wailstry.db")
	if err != nil {
		return nil, err
	}

	service := &DatabaseService{db: db}
	
	if err := service.initDatabase(); err != nil {
		return nil, err
	}

	return service, nil
}

func (s *DatabaseService) initDatabase() error {
	// Create users table
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT UNIQUE NOT NULL,
			email_verified BOOLEAN DEFAULT FALSE,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return err
	}

	// Create email_verifications table
	_, err = s.db.Exec(`
		CREATE TABLE IF NOT EXISTS email_verifications (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			token TEXT UNIQUE NOT NULL,
			expires_at DATETIME NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
		)
	`)
	if err != nil {
		return err
	}

	return nil
}

func (s *DatabaseService) CreateUser(email string) (*models.User, error) {
	result, err := s.db.Exec(
		"INSERT INTO users (email, email_verified) VALUES (?, ?)",
		email, false,
	)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return s.GetUserByID(int(id))
}

func (s *DatabaseService) GetUserByID(id int) (*models.User, error) {
	var user models.User
	err := s.db.QueryRow(
		"SELECT id, email, email_verified, created_at, updated_at FROM users WHERE id = ?",
		id,
	).Scan(&user.ID, &user.Email, &user.EmailVerified, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *DatabaseService) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := s.db.QueryRow(
		"SELECT id, email, email_verified, created_at, updated_at FROM users WHERE email = ?",
		email,
	).Scan(&user.ID, &user.Email, &user.EmailVerified, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *DatabaseService) UpdateUserVerification(userID int, verified bool) error {
	_, err := s.db.Exec(
		"UPDATE users SET email_verified = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		verified, userID,
	)
	return err
}

func (s *DatabaseService) CreateEmailVerification(userID int, token string, expiresAt time.Time) error {
	_, err := s.db.Exec(
		"INSERT INTO email_verifications (user_id, token, expires_at) VALUES (?, ?, ?)",
		userID, token, expiresAt,
	)
	return err
}

func (s *DatabaseService) GetEmailVerificationByToken(token string) (*models.EmailVerification, error) {
	var verification models.EmailVerification
	err := s.db.QueryRow(
		"SELECT id, user_id, token, expires_at, created_at FROM email_verifications WHERE token = ?",
		token,
	).Scan(&verification.ID, &verification.UserID, &verification.Token, &verification.ExpiresAt, &verification.CreatedAt)

	if err != nil {
		return nil, err
	}

	return &verification, nil
}

func (s *DatabaseService) DeleteEmailVerification(token string) error {
	_, err := s.db.Exec("DELETE FROM email_verifications WHERE token = ?", token)
	return err
}

func (s *DatabaseService) CleanExpiredVerifications() error {
	_, err := s.db.Exec("DELETE FROM email_verifications WHERE expires_at < ?", time.Now())
	return err
}

func (s *DatabaseService) Close() error {
	return s.db.Close()
}