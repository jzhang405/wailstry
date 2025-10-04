import { useState, useEffect } from 'react';
import logo from './assets/images/logo-universal.png';
import './App.css';
import { RegisterUser, VerifyEmail, ValidateToken } from "../wailsjs/go/main/App";

function App() {
    const [currentView, setCurrentView] = useState('register'); // 'register', 'verify', 'success'
    const [email, setEmail] = useState('');
    const [verificationToken, setVerificationToken] = useState('');
    const [message, setMessage] = useState('');
    const [isLoading, setIsLoading] = useState(false);
    const [user, setUser] = useState(null);
    const [jwtToken, setJwtToken] = useState('');

    // Check if user is already logged in on app start
    useEffect(() => {
        const savedToken = localStorage.getItem('jwt_token');
        if (savedToken) {
            ValidateToken(savedToken).then(result => {
                if (result.success) {
                    setUser(result.user);
                    setJwtToken(savedToken);
                    setCurrentView('success');
                } else {
                    localStorage.removeItem('jwt_token');
                }
            });
        }
    }, []);

    const handleRegister = async (e) => {
        e.preventDefault();
        if (!email.trim()) {
            setMessage('Please enter your email address');
            return;
        }

        setIsLoading(true);
        setMessage('');

        try {
            const result = await RegisterUser(email);
            if (result.success) {
                setMessage('Registration successful! Check your email for verification link.');
                // In a real app, the token would be sent via email
                // For demo purposes, we'll show it and allow manual verification
                setVerificationToken(result.verify_token);
                setCurrentView('verify');
            } else {
                setMessage(`Error: ${result.error}`);
            }
        } catch (error) {
            setMessage(`Error: ${error.message}`);
        } finally {
            setIsLoading(false);
        }
    };

    const handleVerify = async (e) => {
        e.preventDefault();
        if (!verificationToken.trim()) {
            setMessage('Please enter verification token');
            return;
        }

        setIsLoading(true);
        setMessage('');

        try {
            const result = await VerifyEmail(verificationToken);
            if (result.success) {
                setUser(result.user);
                setJwtToken(result.token);
                localStorage.setItem('jwt_token', result.token);
                setMessage('Email verified successfully! You are now logged in.');
                setCurrentView('success');
            } else {
                setMessage(`Error: ${result.error}`);
            }
        } catch (error) {
            setMessage(`Error: ${error.message}`);
        } finally {
            setIsLoading(false);
        }
    };

    const handleLogout = () => {
        localStorage.removeItem('jwt_token');
        setUser(null);
        setJwtToken('');
        setEmail('');
        setVerificationToken('');
        setMessage('');
        setCurrentView('register');
    };

    return (
        <div id="App">
            <img src={logo} id="logo" alt="logo"/>
            
            <div className="container">
                {currentView === 'register' && (
                    <div className="registration-form">
                        <h2>User Registration</h2>
                        <form onSubmit={handleRegister}>
                            <div className="input-group">
                                <input
                                    type="email"
                                    placeholder="Enter your email"
                                    value={email}
                                    onChange={(e) => setEmail(e.target.value)}
                                    className="input"
                                    disabled={isLoading}
                                />
                            </div>
                            <button type="submit" className="btn" disabled={isLoading}>
                                {isLoading ? 'Registering...' : 'Register'}
                            </button>
                        </form>
                        {message && <div className="message">{message}</div>}
                    </div>
                )}

                {currentView === 'verify' && (
                    <div className="verification-form">
                        <h2>Email Verification</h2>
                        <p>Please verify your email address to complete registration.</p>
                        <form onSubmit={handleVerify}>
                            <div className="input-group">
                                <input
                                    type="text"
                                    placeholder="Enter verification token"
                                    value={verificationToken}
                                    onChange={(e) => setVerificationToken(e.target.value)}
                                    className="input"
                                    disabled={isLoading}
                                />
                                <small>
                                    Demo: Copy this token: {verificationToken}
                                </small>
                            </div>
                            <button type="submit" className="btn" disabled={isLoading}>
                                {isLoading ? 'Verifying...' : 'Verify Email'}
                            </button>
                        </form>
                        {message && <div className="message">{message}</div>}
                        <button 
                            className="btn-secondary" 
                            onClick={() => setCurrentView('register')}
                        >
                            Back to Registration
                        </button>
                    </div>
                )}

                {currentView === 'success' && user && (
                    <div className="success-view">
                        <h2>Registration Successful!</h2>
                        <div className="user-info">
                            <p><strong>Email:</strong> {user.email}</p>
                            <p><strong>Status:</strong> {user.email_verified ? 'Verified' : 'Not Verified'}</p>
                            <p><strong>User ID:</strong> {user.id}</p>
                        </div>
                        <div className="token-info">
                            <p><strong>JWT Token:</strong></p>
                            <code>{jwtToken.substring(0, 50)}...</code>
                        </div>
                        <button className="btn" onClick={handleLogout}>
                            Logout
                        </button>
                    </div>
                )}
            </div>
        </div>
    )
}

export default App
