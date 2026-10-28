package auth

import (
	"testing"
	"time"
)

func TestGenerateToken(t *testing.T) {
	tests := []struct {
		name        string
		secret      []byte
		issuer      string
		userID      string
		username    string
		role        string
		ttl         time.Duration
		errText     string
		ErrGenToken bool
	}{
		{
			name:     "success case",
			secret:   []byte("secret-jwt-quality-control-go-service"),
			issuer:   "quality-control-go",
			userID:   "1",
			username: "admin",
			role:     "admin",
			ttl:      30 * time.Minute,
			errText:  "",
		},
		{
			name:     "secret is empty case",
			secret:   []byte(""),
			issuer:   "quality-control-go",
			userID:   "1",
			username: "admin",
			role:     "admin",
			ttl:      30 * time.Minute,
			errText:  "secret is empty",
		},
		{
			name:     "issuer is empty case",
			secret:   []byte("secret-jwt-quality-control-go-service"),
			issuer:   "",
			userID:   "1",
			username: "admin",
			role:     "admin",
			ttl:      30 * time.Minute,
			errText:  "issuer is empty",
		},
		{
			name:     "userID is empty case",
			secret:   []byte("secret-jwt-quality-control-go-service"),
			issuer:   "quality-control-go",
			userID:   "",
			username: "admin",
			role:     "admin",
			ttl:      30 * time.Minute,
			errText:  "userID is empty",
		},
		{
			name:     "username is empty case",
			secret:   []byte("secret-jwt-quality-control-go-service"),
			issuer:   "quality-control-go",
			userID:   "1",
			username: "",
			role:     "admin",
			ttl:      30 * time.Minute,
			errText:  "username is empty",
		},
		{
			name:     "role is empty case",
			secret:   []byte("secret-jwt-quality-control-go-service"),
			issuer:   "quality-control-go",
			userID:   "1",
			username: "admin",
			role:     "",
			ttl:      30 * time.Minute,
			errText:  "role is empty",
		},
		{
			name:     "ttl equal null case",
			secret:   []byte("secret-jwt-quality-control-go-service"),
			issuer:   "quality-control-go",
			userID:   "1",
			username: "admin",
			role:     "admin",
			ttl:      0 * time.Minute,
			errText:  "ttl is less than or equal to zero",
		},
		{
			name:        "error generation token case",
			secret:      []byte("secret-jwt-quality-control-go-service"),
			issuer:      "quality-control-go",
			userID:      "1",
			username:    "admin",
			role:        "admin",
			ttl:         30 * time.Minute,
			errText:     "",
			ErrGenToken: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := GenerateToken(tt.secret, tt.issuer, tt.userID, tt.username, tt.role, tt.ttl)
			if tt.errText != "" && err != nil {
				if err.Error() != tt.errText {
					t.Errorf("test name = %v; expected error = %v; actually error = %v", tt.name, err, tt.errText)
				}
			}

		})
	}
}

func TestParseToken(t *testing.T) {
	tests := []struct {
		name       string
		trueSecret []byte
		fakeSecret []byte
		trueIssuer string
		fakeIssuer string
		userID     string
		username   string
		role       string
		ttl        time.Duration
		errText    string
	}{
		{
			name:       "success case",
			trueSecret: []byte("test-secret-jwt-quality-control-go-service"),
			trueIssuer: "quality-control-go",
			userID:     "1",
			username:   "admin",
			role:       "admin",
			ttl:        30 * time.Minute,
			errText:    "",
		},
		{
			name:       "invalid issuer value case",
			trueSecret: []byte("test-secret-jwt-quality-control-go-service"),
			trueIssuer: "quality-control-go",
			fakeIssuer: "fake-quality-control-go",
			userID:     "1",
			username:   "admin",
			role:       "admin",
			ttl:        30 * time.Minute,
			errText:    "failed parse jwt token with error: token has invalid claims: token has invalid issuer",
		},
		{
			name:       "invalid secret value case",
			trueSecret: []byte("test-secret-jwt-quality-control-go-service"),
			fakeSecret: []byte("fake-secret-jwt-quality-control-go-service"),
			trueIssuer: "quality-control-go",
			fakeIssuer: "fake-quality-control-go",
			userID:     "1",
			username:   "admin",
			role:       "admin",
			ttl:        30 * time.Minute,
			errText:    "failed parse jwt token with error: token signature is invalid: signature is invalid",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			switch {
			case tt.name == "success case":
				claims := &Claims{}

				token, err := GenerateToken(tt.trueSecret, tt.trueIssuer, tt.userID, tt.username, tt.role, tt.ttl)
				if err != nil {
					t.Fatal(err)
				}

				claims, err = ParseToken(tt.trueSecret, token, tt.trueIssuer)
				if err != nil {
					if err.Error() != tt.errText {
						t.Log(token)
						t.Fatalf("test name = %v; expected error = %v; actually error = %v", tt.name, tt.errText, err)
					}
				}

				if claims.Subject != tt.userID ||
					claims.Username != tt.username ||
					claims.Role != tt.role ||
					claims.Issuer != tt.trueIssuer {
					t.Fatalf("test name = %v;\n expected value claims: subject = %v, username = %v, role = %v, issuer = %v;\n actually value claims: subject = %v, username = %v, role = %v, issuer = %v;\n", tt.name, claims.Subject, claims.Username, claims.Role, claims.Issuer, tt.userID, tt.username, tt.role, tt.trueIssuer)
				}

			case tt.name == "invalid issuer value case":
				token, err := GenerateToken(tt.trueSecret, tt.fakeIssuer, tt.userID, tt.username, tt.role, tt.ttl)
				if err != nil {
					t.Fatal(err)
				}

				_, err = ParseToken(tt.trueSecret, token, tt.trueIssuer)
				if err != nil {
					if err.Error() != tt.errText {
						t.Fatalf("test name = %v; expected error = %v; actually error = %v", tt.name, tt.errText, err)
					}
				}
			case tt.name == "invalid secret value case":
				token, err := GenerateToken(tt.fakeSecret, tt.trueIssuer, tt.userID, tt.username, tt.role, tt.ttl)
				if err != nil {
					t.Fatal(err)
				}

				_, err = ParseToken(tt.trueSecret, token, tt.trueIssuer)
				if err != nil {
					if err.Error() != tt.errText {
						t.Fatalf("test name = %v; expected error = %v; actually error = %v", tt.name, tt.errText, err)
					}
				}
			}
		})
	}
}
