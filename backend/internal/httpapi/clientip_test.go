package httpapi

import (
	"net/http/httptest"
	"testing"
)

func TestClientIPResolver(t *testing.T) {
	cases := []struct {
		name string
		hops int
		xff  []string
		want string
	}{
		{"sem proxy ignora o header", 0, []string{"6.6.6.6"}, "192.0.2.1"},
		{"um proxy usa o último", 1, []string{"6.6.6.6, 203.0.113.7"}, "203.0.113.7"},
		{"cliente sem header falso", 1, []string{"203.0.113.7"}, "203.0.113.7"},
		{"headers repetidos contam juntos", 1, []string{"6.6.6.6", "203.0.113.7"}, "203.0.113.7"},
		{"dois proxies", 2, []string{"6.6.6.6, 203.0.113.7, 10.0.0.2"}, "203.0.113.7"},
		{"menos itens que proxies cai no RemoteAddr", 2, []string{"203.0.113.7"}, "192.0.2.1"},
		{"espaços e itens vazios", 1, []string{" 6.6.6.6 ,, 203.0.113.7 "}, "203.0.113.7"},
	}
	for _, c := range cases {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = "192.0.2.1:5555"
		for _, v := range c.xff {
			r.Header.Add("X-Forwarded-For", v)
		}
		if got := clientIPResolver(c.hops)(r); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
