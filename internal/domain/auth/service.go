package authdomain

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	"uuid"

	"gohat/internal/provider/db/sqlc"
	"gohat/internal/shared/config"
	"gohat/internal/shared/routes"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type Service struct {
	authRepo          *repository
	cfg               *config.Config
	googleOauthConfig *oauth2.Config
}

func NewService(authRepo *repository, cfg *config.Config) *Service {
	redirectURL := fmt.Sprintf("http://%s%s%s", cfg.Host, cfg.Port, routes.ILoginGoogleCallback)

	googleOauthConfig := &oauth2.Config{
		ClientID:     cfg.GoogleClientID,
		ClientSecret: cfg.GoogleClientSecret,
		RedirectURL:  redirectURL,
		Endpoint:     google.Endpoint,
		Scopes: []string{
			"https://www.googleapis.com/auth/userinfo.email",
			"https://www.googleapis.com/auth/userinfo.profile",
		},
	}
	return &Service{
		cfg:               cfg,
		googleOauthConfig: googleOauthConfig,
		authRepo:          authRepo,
	}
}

func (s *Service) GenerateGoogleLoginURL(ctx context.Context) string {
	return s.googleOauthConfig.AuthCodeURL("todo")
}

type googleUserInfo struct {
	Email         string `json:"email"`
	FamilyName    string `json:"family_name"`
	GivenName     string `json:"given_name"`
	HD            string `json:"hd"`
	ID            string `json:"id"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
	VerifiedEmail bool   `json:"verified_email"`
}

func (s *Service) ProcessGoogleLogin(ctx context.Context, code, state string) (sqlc.Session, error) {
	token, err := s.googleOauthConfig.Exchange(ctx, code)
	if err != nil {
		return sqlc.Session{}, err
	}

	url := "https://www.googleapis.com/oauth2/v2/userinfo?access_token=" + token.AccessToken
	res, err := http.Get(url)
	if err != nil {
		return sqlc.Session{}, err
	}
	defer func() { _ = res.Body.Close() }()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return sqlc.Session{}, err
	}

	var userInfo googleUserInfo
	if err := json.Unmarshal(data, &userInfo); err != nil {
		return sqlc.Session{}, fmt.Errorf("unmarshal user info: %w", err)
	}

	if !userInfo.VerifiedEmail {
		return sqlc.Session{}, fmt.Errorf("user email is not verified")
	}

	user, err := s.authRepo.GetOrCreateUser(ctx, sqlc.GetOrCreateUserWithGoogleIDParams{
		Email:    userInfo.Email,
		GoogleID: userInfo.ID,
	})
	if err != nil {
		return sqlc.Session{}, fmt.Errorf("get or create user: %w", err)
	}

	session, err := s.authRepo.CreateSession(ctx, nil, sqlc.CreateSessionParams{
		ID:        uuid.NewV7(),
		UserID:    user.ID,
		ExpiresAt: time.Now().UTC().Add(time.Hour * 24 * 14),
	})
	if err != nil {
		return sqlc.Session{}, fmt.Errorf("create session: %w", err)
	}

	return session, nil
}

func (s *Service) VerifySession(ctx context.Context, sessionID string) (sqlc.Session, error) {
	id, err := uuid.Parse(sessionID)
	if err != nil {
		return sqlc.Session{}, fmt.Errorf("parsing session id: %w", err)
	}

	session, err := s.authRepo.GetSession(ctx, nil, id)
	if err != nil {
		return sqlc.Session{}, fmt.Errorf("retrieve session: %w", err)
	}

	if time.Now().After(session.ExpiresAt) {
		return sqlc.Session{}, fmt.Errorf("session expired fof user with id: %d", session.UserID)
	}

	return session, err
}

func (s *Service) Logout(ctx context.Context, sessionIDStr string) error {
	sessionID, err := uuid.Parse(sessionIDStr)
	if err != nil {
		return err
	}

	return s.authRepo.DeleteSession(ctx, nil, sessionID)
}
