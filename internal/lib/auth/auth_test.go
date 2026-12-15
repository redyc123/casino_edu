package auth

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestAuthorization(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	verifier := func(audience string) Verifier {
		keys := &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&key.PublicKey}}
		return Verifier{oidc.NewVerifier("casino", keys, &oidc.Config{ClientID: audience})}
	}
	sign := func(claims map[string]any) string {
		t.Helper()
		payload, err := json.Marshal(claims)
		if err != nil {
			t.Fatal(err)
		}
		encode := base64.RawURLEncoding.EncodeToString
		input := encode([]byte(`{"alg":"RS256","typ":"JWT"}`)) + "." + encode(payload)
		digest := sha256.Sum256([]byte(input))
		sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
		if err != nil {
			t.Fatal(err)
		}
		return "Bearer " + input + "." + encode(sig)
	}
	ctx := t.Context()
	game := verifier("game-api")
	for _, tc := range []struct {
		field string
		value any
		ok    bool
	}{
		{"sub", "alice", true}, {"sub", "", false}, {"iss", "other", false}, {"aud", "bank-api", false},
		{"azp", "other", false}, {"exp", 1, false}, {"realm_access", roles{[]string{"ADMIN"}}, true}, {"realm_access", roles{[]string{"guest"}}, false},
	} {
		claims := map[string]any{"iss": "casino", "exp": time.Now().Add(time.Minute).Unix(), "aud": "game-api", "sub": "alice", "azp": "casino-web", "realm_access": roles{[]string{"USER"}}}
		claims[tc.field] = tc.value
		sub, ok := game.Player(ctx, sign(claims))
		if ok != tc.ok || ok && sub != "alice" {
			t.Errorf("%+v => %q %v", tc, sub, ok)
		}
	}
	bank := verifier("bank-api")
	token := sign(map[string]any{"iss": "casino", "exp": time.Now().Add(time.Minute).Unix(), "aud": "bank-api", "sub": "service", "azp": "game-api", "resource_access": map[string]roles{"bank-api": {[]string{"balance.read"}}}})
	for _, tc := range []struct {
		header, method string
		code           codes.Code
	}{
		{"", "GetBalance", codes.Unauthenticated}, {"invalid", "GetBalance", codes.Unauthenticated}, {"Bearer malformed", "GetBalance", codes.Unauthenticated},
		{token, "GetBalance", codes.OK}, {token, "GetOperation", codes.PermissionDenied}, {token, "ListTransactions", codes.PermissionDenied}, {token, "Other", codes.PermissionDenied},
	} {
		incoming := ctx
		if tc.header != "" {
			incoming = metadata.NewIncomingContext(ctx, metadata.Pairs("authorization", tc.header))
		}
		called := false
		_, err := bank.Bank(incoming, nil, &grpc.UnaryServerInfo{FullMethod: "/bank.v1.BankService/" + tc.method}, func(context.Context, any) (any, error) { called = true; return nil, nil })
		if status.Code(err) != tc.code || called != (tc.code == codes.OK) {
			t.Errorf("%s: %v", tc.method, err)
		}
	}
}
