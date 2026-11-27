package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jwt"

	"tribal-learning/backend/internal/platform/config"
)

type Claims struct {
	Subject string
	Roles   []string
	Token   jwt.Token
}

type Authenticator interface {
	Authenticate(ctx context.Context, bearerToken string) (Claims, error)
}

type DevelopmentAuthenticator struct {
	claims Claims
}

func NewDevelopmentAuthenticator() *DevelopmentAuthenticator {
	return &DevelopmentAuthenticator{
		claims: Claims{
			Subject: "dev-user",
			Roles:   []string{"administrator", "engineer_manager", "developer"},
		},
	}
}

func (a *DevelopmentAuthenticator) Authenticate(context.Context, string) (Claims, error) {
	return a.claims, nil
}

type LogtoAuthenticator struct {
	issuer   string
	audience string
	keySet   jwk.Set
}

func NewLogtoAuthenticator(ctx context.Context, cfg config.LogtoConfig) (*LogtoAuthenticator, error) {
	jwksURL := strings.TrimRight(cfg.Issuer, "/") + "/jwks"
	keySet, err := jwk.Fetch(ctx, jwksURL)
	if err != nil {
		return nil, err
	}

	return &LogtoAuthenticator{
		issuer:   cfg.Issuer,
		audience: cfg.Audience,
		keySet:   keySet,
	}, nil
}

func (a *LogtoAuthenticator) Authenticate(_ context.Context, bearerToken string) (Claims, error) {
	rawToken := strings.TrimSpace(strings.TrimPrefix(bearerToken, "Bearer "))
	if rawToken == "" || rawToken == bearerToken {
		return Claims{}, errors.New("missing bearer token")
	}

	token, err := jwt.Parse(
		[]byte(rawToken),
		jwt.WithKeySet(a.keySet),
		jwt.WithIssuer(a.issuer),
		jwt.WithAudience(a.audience),
	)
	if err != nil {
		return Claims{}, err
	}

	subject, ok := token.Subject()
	if !ok || subject == "" {
		return Claims{}, errors.New("token subject is missing")
	}

	var roles []string
	_ = token.Get("roles", &roles)
	if len(roles) == 0 {
		var role string
		if err := token.Get("role", &role); err == nil && role != "" {
			roles = []string{role}
		}
	}

	return Claims{
		Subject: subject,
		Roles:   roles,
		Token:   token,
	}, nil
}

type contextKey string

const claimsContextKey contextKey = "auth_claims"

func WithClaims(ctx context.Context, claims Claims) context.Context {
	return context.WithValue(ctx, claimsContextKey, claims)
}

func ClaimsFromRequest(r *http.Request) (Claims, bool) {
	claims, ok := r.Context().Value(claimsContextKey).(Claims)
	return claims, ok
}
