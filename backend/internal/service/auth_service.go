package service

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/imam/webugrobot/internal/model"
	"github.com/imam/webugrobot/internal/repository"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/api/idtoken"
)

type AuthService interface {
	Register(ctx context.Context, req RegisterRequest) (*model.User, error)
	Login(ctx context.Context, req LoginRequest) (string, *model.User, error)
	GoogleLogin(ctx context.Context, req GoogleLoginRequest) (string, *model.User, error)
	GetStudentsiteCaptcha(ctx context.Context) (string, string, error)
	StudentsiteLogin(ctx context.Context, req StudentsiteLoginRequest) (string, *model.User, error)
}

type authService struct {
	userRepo repository.UserRepository
}

func NewAuthService(userRepo repository.UserRepository) AuthService {
	return &authService{userRepo: userRepo}
}

type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	NPM      string `json:"npm"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type GoogleLoginRequest struct {
	Credential string `json:"credential" binding:"required"`
}

type StudentsiteLoginRequest struct {
	Username      string `json:"username" binding:"required"`
	Password      string `json:"password" binding:"required"`
	Captcha       string `json:"captcha" binding:"required"`
	SessionCookie string `json:"session_cookie" binding:"required"`
}

func (s *authService) generateJWT(user *model.User) (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "super_secret_jwt_key_please_change"
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	})

	return token.SignedString([]byte(secret))
}

func (s *authService) Register(ctx context.Context, req RegisterRequest) (*model.User, error) {
	existingUser, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, errors.New("email already in use")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	user := &model.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		Role:         "user", // default role
		NPM:          req.NPM,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	err = s.userRepo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *authService) Login(ctx context.Context, req LoginRequest) (string, *model.User, error) {
	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return "", nil, err
	}
	if user == nil {
		return "", nil, errors.New("invalid email or password")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		return "", nil, errors.New("invalid email or password")
	}

	token, err := s.generateJWT(user)
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

func (s *authService) GoogleLogin(ctx context.Context, req GoogleLoginRequest) (string, *model.User, error) {
	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	payload, err := idtoken.Validate(ctx, req.Credential, clientID)
	if err != nil {
		return "", nil, errors.New("invalid google token: " + err.Error())
	}

	email, ok := payload.Claims["email"].(string)
	if !ok {
		return "", nil, errors.New("google token does not contain email")
	}

	name, _ := payload.Claims["name"].(string)

	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return "", nil, err
	}

	if user == nil {
		now := time.Now()
		user = &model.User{
			Name:         name,
			Email:        email,
			PasswordHash: "", // Google users might not have a password
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := s.userRepo.Create(ctx, user); err != nil {
			return "", nil, err
		}
	}

	token, err := s.generateJWT(user)
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

func (s *authService) GetStudentsiteCaptcha(ctx context.Context) (string, string, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return "", "", err
	}

	client := &http.Client{
		Jar:     jar,
		Timeout: 20 * time.Second,
	}

	reqLogin, err := http.NewRequestWithContext(ctx, "GET", "https://studentsite.gunadarma.ac.id/index.php/site/login", nil)
	if err != nil {
		return "", "", err
	}
	reqLogin.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Safari/537.36")

	respLogin, err := client.Do(reqLogin)
	if err != nil {
		return "", "", err
	}
	respLogin.Body.Close()

	var sessionCookie string
	for _, cookie := range jar.Cookies(reqLogin.URL) {
		if cookie.Name == "PHPSESSID" {
			sessionCookie = cookie.Value
			break
		}
	}
	if sessionCookie == "" {
		cookies := jar.Cookies(reqLogin.URL)
		if len(cookies) > 0 {
			sessionCookie = cookies[0].Value
		} else {
			return "", "", errors.New("failed to get session cookie from studentsite")
		}
	}

	reqCaptcha, err := http.NewRequestWithContext(ctx, "GET", "https://studentsite.gunadarma.ac.id/index.php/site/captcha", nil)
	if err != nil {
		return "", "", err
	}
	reqCaptcha.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Safari/537.36")

	respCaptcha, err := client.Do(reqCaptcha)
	if err != nil {
		return "", "", err
	}
	defer respCaptcha.Body.Close()

	imgBytes, err := io.ReadAll(respCaptcha.Body)
	if err != nil {
		return "", "", err
	}

	base64Img := base64.StdEncoding.EncodeToString(imgBytes)
	return base64Img, sessionCookie, nil
}

func (s *authService) StudentsiteLogin(ctx context.Context, req StudentsiteLoginRequest) (string, *model.User, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return "", nil, err
	}

	u, _ := url.Parse("https://studentsite.gunadarma.ac.id")
	jar.SetCookies(u, []*http.Cookie{
		{
			Name:  "PHPSESSID",
			Value: req.SessionCookie,
		},
	})

	client := &http.Client{
		Jar:     jar,
		Timeout: 20 * time.Second,
	}

	formData := url.Values{
		"username": {req.Username},
		"password": {req.Password},
		"captcha":  {req.Captcha},
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", "https://studentsite.gunadarma.ac.id/index.php/site/login", strings.NewReader(formData.Encode()))
	if err != nil {
		return "", nil, err
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	httpReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Safari/537.36")

	resp, err := client.Do(httpReq)
	if err != nil {
		return "", nil, errors.New("failed to connect to studentsite: " + err.Error())
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", nil, err
	}
	bodyStr := string(bodyBytes)

	// Check for a sign of successful login
	if !strings.Contains(bodyStr, "NPM:") && !strings.Contains(bodyStr, "logout") && !strings.Contains(bodyStr, req.Username) {
		return "", nil, errors.New("invalid studentsite credentials")
	}

	// Extract NPM using regex
	npmRegex := regexp.MustCompile(`(?i)NPM:\s*(\d{8})`)
	npmMatches := npmRegex.FindStringSubmatch(bodyStr)
	npm := ""
	if len(npmMatches) > 1 {
		npm = npmMatches[1]
	}

	name := req.Username
	email := req.Username + "@student.gunadarma.ac.id"

	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return "", nil, err
	}

	if user == nil {
		now := time.Now()
		user = &model.User{
			Name:         name,
			Email:        email,
			PasswordHash: "",
			Role:         "user",
			NPM:          npm,
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := s.userRepo.Create(ctx, user); err != nil {
			return "", nil, err
		}
	}

	token, err := s.generateJWT(user)
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}
