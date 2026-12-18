// Package auth implementa tokens JWT (HS256) e hash de senha (PBKDF2-SHA256) só com a stdlib.
package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

var ErrInvalidToken = errors.New("token inválido")

type Claims struct {
	UserID    string `json:"sub"`
	OrgID     string `json:"org"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
}

type Issuer struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

func NewIssuer(secret string, ttl time.Duration) *Issuer {
	return &Issuer{secret: []byte(secret), ttl: ttl, now: time.Now}
}

var b64 = base64.RawURLEncoding

// O header é fixo: aceitar só HS256 elimina ataques de "alg: none" e confusão de algoritmo.
var header = b64.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))

func (i *Issuer) Issue(userID, orgID string) (string, time.Time, error) {
	now := i.now()
	exp := now.Add(i.ttl)
	payload, err := json.Marshal(Claims{UserID: userID, OrgID: orgID, IssuedAt: now.Unix(), ExpiresAt: exp.Unix()})
	if err != nil {
		return "", time.Time{}, err
	}
	unsigned := header + "." + b64.EncodeToString(payload)
	return unsigned + "." + i.sign(unsigned), exp, nil
}

func (i *Issuer) Verify(token string) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] != header {
		return Claims{}, ErrInvalidToken
	}
	expected := i.sign(parts[0] + "." + parts[1])
	if !hmac.Equal([]byte(expected), []byte(parts[2])) {
		return Claims{}, ErrInvalidToken
	}
	raw, err := b64.DecodeString(parts[1])
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	var c Claims
	if err := json.Unmarshal(raw, &c); err != nil || c.UserID == "" || c.OrgID == "" {
		return Claims{}, ErrInvalidToken
	}
	if i.now().Unix() >= c.ExpiresAt {
		return Claims{}, ErrInvalidToken
	}
	return c, nil
}

func (i *Issuer) sign(s string) string {
	m := hmac.New(sha256.New, i.secret)
	m.Write([]byte(s))
	return b64.EncodeToString(m.Sum(nil))
}
