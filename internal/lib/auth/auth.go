package auth

import (
	"context"
	"errors"
	"github.com/coreos/go-oidc/v3/oidc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"slices"
	"strings"
)

type Verifier struct{ *oidc.IDTokenVerifier }

func New(ctx context.Context, issuer, realm, aud string) Verifier {
	keys := oidc.NewRemoteKeySet(ctx, realm+"/protocol/openid-connect/certs")
	return Verifier{oidc.NewVerifier(issuer, keys, &oidc.Config{ClientID: aud})}
}

type roles struct {
	Roles []string `json:"roles"`
}
type claims struct {
	Realm   roles            `json:"realm_access"`
	Clients map[string]roles `json:"resource_access"`
	Client  string           `json:"azp"`
}

func (v Verifier) check(ctx context.Context, header string) (string, claims, error) {
	var c claims
	raw, ok := strings.CutPrefix(header, "Bearer ")
	if !ok {
		return "", c, errors.New("missing token")
	}
	t, err := v.Verify(ctx, raw)
	if err != nil {
		return "", c, err
	}
	if t.Subject == "" {
		return "", c, errors.New("missing subject")
	}
	err = t.Claims(&c)
	return t.Subject, c, err
}
func (v Verifier) Player(ctx context.Context, h string) (string, bool) {
	sub, c, err := v.check(ctx, h)
	return sub, err == nil && c.Client == "casino-web" && (slices.Contains(c.Realm.Roles, "USER") || slices.Contains(c.Realm.Roles, "ADMIN"))
}
func (v Verifier) Bank(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
	headers := metadata.ValueFromIncomingContext(ctx, "authorization")
	denied := status.Error(codes.Unauthenticated, "service token required")
	if len(headers) != 1 {
		return nil, denied
	}
	_, c, err := v.check(ctx, headers[0])
	if err != nil {
		return nil, denied
	}
	role := map[string]string{"/bank.v1.BankService/GetBalance": "balance.read", "/bank.v1.BankService/GetOperation": "operations.read", "/bank.v1.BankService/ListTransactions": "transactions.read"}[info.FullMethod]
	if role == "" || c.Client != "game-api" || !slices.Contains(c.Clients["bank-api"].Roles, role) {
		return nil, status.Error(codes.PermissionDenied, "missing service role")
	}
	return next(ctx, req)
}
