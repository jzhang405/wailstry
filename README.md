# Wails3 User Registration System

A complete user registration system built with Wails3 framework, featuring email verification and JWT authentication.

## Features

- ✅ **Email-based Registration** - Users can register with their email address
- ✅ **Email Verification** - Secure verification tokens with 24-hour expiration
- ✅ **JWT Authentication** - Automatic login after successful verification
- ✅ **SQLite Database** - Persistent storage for users and verification tokens
- ✅ **React Frontend** - Modern, responsive user interface
- ✅ **Session Management** - Persistent login state with localStorage

## Tech Stack

- **Backend**: Wails3 (Go) with SQLite database
- **Frontend**: React with modern hooks and state management
- **Authentication**: JWT tokens with secure validation
- **Database**: SQLite with proper schema design

## Project Structure

```
wailstry/
├── app.go                 # Main application with registration APIs
├── main.go               # Application entry point
├── models/               # Data models
│   ├── user.go           # User model
│   └── email_verification.go # Email verification model
├── services/             # Business logic services
│   ├── auth.go           # Authentication service
│   └── database.go       # Database service
├── frontend/             # React frontend
│   └── src/
│       ├── App.jsx       # Main React component
│       └── App.css       # Styling
└── wails.json            # Wails configuration
```

## Installation & Setup

### Prerequisites

- Go 1.23 or later
- Node.js 18+ and npm
- Wails CLI v2.10.1+

### Development

1. **Clone the repository**
   ```bash
   git clone https://github.com/jzhang405/wailstry.git
   cd wailstry/wailstry
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   cd frontend && npm install && cd ..
   ```

3. **Run in development mode**
   ```bash
   wails dev
   ```

### Production Build

```bash
wails build
```

The built application will be available in the `build/bin/` directory.

## Usage

### Registration Flow

1. **User Registration**
   - Enter email address in the registration form
   - System validates email format and checks for duplicates
   - Verification token is generated and "sent" (displayed for demo)

2. **Email Verification**
   - User enters the verification token
   - System validates the token and expiration
   - Upon successful verification, user is automatically logged in
   - JWT token is generated and stored in localStorage

3. **Automatic Login**
   - JWT token persists across application restarts
   - User remains logged in until they manually logout

### API Endpoints

The application exposes the following backend APIs:

- `RegisterUser(email)` - Register a new user with email validation
- `VerifyEmail(token)` - Verify email address with token
- `ValidateToken(token)` - Validate JWT token and return user info

## Database Schema

### Users Table
- `id` - Primary key
- `email` - Unique email address
- `email_verified` - Boolean verification status
- `created_at` - Registration timestamp
- `updated_at` - Last update timestamp

### Email Verifications Table
- `id` - Primary key
- `user_id` - Foreign key to users table
- `token` - Unique verification token
- `expires_at` - Token expiration timestamp
- `created_at` - Creation timestamp

## Security Features

- **Email Validation**: Comprehensive email format validation
- **Duplicate Prevention**: Prevents registration with existing emails
- **Secure Tokens**: Cryptographically secure verification tokens
- **JWT Expiration**: 24-hour token expiration
- **Token Cleanup**: Automatic cleanup of expired verification tokens

## Development Notes

### Demo Mode
In the current implementation, verification tokens are displayed in the UI for demo purposes. In a production environment:

1. Replace the token display with actual email sending
2. Use a proper email service (SMTP, SendGrid, etc.)
3. Implement proper error handling for email delivery failures

### JWT Secret
Change the JWT secret in `app.go` for production use:
```go
jwtSecret := "your-secure-production-secret"
```

### Database
SQLite database file (`wailstry.db`) is created automatically in the application directory.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## License

This project is licensed under the MIT License.

## Acknowledgments

- Built with [Wails](https://wails.io/) - The framework for building desktop apps using Go & Web Technologies
- React frontend with modern hooks and state management
- JWT authentication using [golang-jwt/jwt](https://github.com/golang-jwt/jwt)