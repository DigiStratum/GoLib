package oauth2

import (
	"strings"
	"testing"
)

func TestGuidAccessTokenBuilderAndJSONRoundTrip(t *testing.T) {
	token := NewGuidAccessTokenBuilder().
		SetAccessToken("access-token").
		SetRefreshToken("refresh-token").
		SetExpiresIn(60).
		SetScopes([]string{"read", "write"}).
		SetTokenId("token-id").
		Build()

	if token.TokenType != "Bearer" || token.AccessToken != "access-token" {
		t.Fatalf("unexpected token identity fields: %#v", token)
	}
	if token.RefreshToken != "refresh-token" || token.ExpiresIn != 60 || token.Scopes != "read write" {
		t.Fatalf("unexpected token configuration: %#v", token)
	}
	if token.TokenId != "token-id" || token.expiresAt == nil {
		t.Fatalf("token ID or expiration was not set: %#v", token)
	}

	encoded, err := token.ToJson()
	if err != nil {
		t.Fatal(err)
	}
	decoded := NewGuidAccessTokenFromJson([]byte(*encoded))
	if decoded == nil {
		t.Fatalf("failed to decode valid token JSON: %s", *encoded)
	}
	if decoded.AccessToken != token.AccessToken ||
		decoded.RefreshToken != token.RefreshToken ||
		decoded.ExpiresIn != token.ExpiresIn ||
		decoded.Scopes != token.Scopes ||
		decoded.TokenId != token.TokenId {
		t.Fatalf("JSON round trip changed token fields: got %#v, want %#v", decoded, token)
	}
	if NewGuidAccessTokenFromJson([]byte("{")) != nil {
		t.Fatal("expected invalid token JSON to return nil")
	}
}

func TestGuidAccessTokenBuilderLeavesOptionalFieldsUnset(t *testing.T) {
	token := NewGuidAccessTokenBuilder().
		SetExpiresIn(0).
		SetScopes(nil).
		Build()
	if token.ExpiresIn != 0 || token.expiresAt != nil || token.Scopes != "" {
		t.Fatalf("unexpected optional token fields: %#v", token)
	}
}

func TestAccessTokenMetadataJSONRoundTrip(t *testing.T) {
	metadata := NewAccessTokenMetadata()
	metadata.SetIssuedAt(100)
	metadata.SetExpiresAt(200)
	metadata.SetScope("read write")
	if metadata.GetIssuedAt() != 100 || metadata.GetExpiresAt() != 200 || metadata.GetScope() != "read write" {
		t.Fatal("metadata accessors did not preserve values")
	}

	encoded, err := metadata.(*accessTokenMetadata).ToJson()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(*encoded, `"issued":100`) ||
		!strings.Contains(*encoded, `"expires":200`) ||
		!strings.Contains(*encoded, `"scope":"read write"`) {
		t.Fatalf("unexpected metadata JSON: %s", *encoded)
	}

	decoded := NewAccessTokenMetadata().(*accessTokenMetadata)
	if err := decoded.FromJson(*encoded); err != nil {
		t.Fatal(err)
	}
	if decoded.GetIssuedAt() != 100 || decoded.GetExpiresAt() != 200 || decoded.GetScope() != "read write" {
		t.Fatal("metadata JSON round trip changed values")
	}
	if err := decoded.FromJson("{"); err == nil {
		t.Fatal("expected malformed metadata JSON to return an error")
	}
}

func TestTokenTimeReportsFutureAndPastExpirations(t *testing.T) {
	timeSource := NewTokenTime()
	future := timeSource.ExpiresAt(60)
	remaining := timeSource.ExpiresIn(future)
	if remaining <= 0 || remaining > 60 || timeSource.IsExpired(future) {
		t.Fatalf("future expiration was reported incorrectly: remaining=%d", remaining)
	}

	past := timeSource.ExpiresAt(-1)
	if remaining := timeSource.ExpiresIn(past); remaining != 0 {
		t.Fatalf("expired token should have no remaining time, got %d", remaining)
	}
	if !timeSource.IsExpired(past) {
		t.Fatal("past expiration was not reported as expired")
	}
}
