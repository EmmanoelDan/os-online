package auth

import (
	"strings"
	"testing"
	"time"
)

func TestTokenRoundTrip(t *testing.T) {
	iss := NewIssuer(strings.Repeat("s", 32), time.Hour)
	tok, _, err := iss.Issue("user-1", "org-1")
	if err != nil {
		t.Fatal(err)
	}
	c, err := iss.Verify(tok)
	if err != nil {
		t.Fatal(err)
	}
	if c.UserID != "user-1" || c.OrgID != "org-1" {
		t.Fatalf("claims inesperadas: %+v", c)
	}
}

func TestTokenRejectsTamperingAndExpiry(t *testing.T) {
	iss := NewIssuer(strings.Repeat("s", 32), time.Hour)
	tok, _, _ := iss.Issue("user-1", "org-1")
	parts := strings.Split(tok, ".")

	other := NewIssuer(strings.Repeat("x", 32), time.Hour)
	forged, _, _ := other.Issue("user-1", "org-2")
	fparts := strings.Split(forged, ".")

	cases := map[string]string{
		"payload trocado":  parts[0] + "." + fparts[1] + "." + parts[2],
		"outra chave":      forged,
		"alg none":         "eyJhbGciOiJub25lIn0." + parts[1] + ".",
		"lixo":             "abc",
		"assinatura vazia": parts[0] + "." + parts[1] + ".",
	}
	for name, tk := range cases {
		if _, err := iss.Verify(tk); err == nil {
			t.Errorf("%s: deveria falhar", name)
		}
	}

	iss.now = func() time.Time { return time.Now().Add(2 * time.Hour) }
	if _, err := iss.Verify(tok); err == nil {
		t.Error("token expirado deveria falhar")
	}
}

func TestPassword(t *testing.T) {
	h, err := HashPassword("segredo-123", 1000)
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(h, "segredo-123") {
		t.Error("senha correta rejeitada")
	}
	if CheckPassword(h, "segredo-124") {
		t.Error("senha errada aceita")
	}
	h2, _ := HashPassword("segredo-123", 1000)
	if h == h2 {
		t.Error("salt deveria tornar os hashes diferentes")
	}
	for _, bad := range []string{"", "md5$1$a$b", "pbkdf2_sha256$x$a$b", "pbkdf2_sha256$1000$!!$!!"} {
		if CheckPassword(bad, "x") {
			t.Errorf("hash malformado aceito: %q", bad)
		}
	}
}
