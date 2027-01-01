package services

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"testing"
	"time"
	"uuid"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/golang-jwt/jwt/v5"
	mssql "github.com/microsoft/go-mssqldb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/turnerbenjamin/heterogen_portal/internal/constants"
	"github.com/turnerbenjamin/heterogen_portal/internal/db"
	"github.com/turnerbenjamin/heterogen_portal/internal/etc"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/entities"
	"github.com/turnerbenjamin/heterogen_portal/internal/model/permissions"

	"golang.org/x/oauth2"
)

func TestNewAuthService(t *testing.T) {
	t.Parallel()
	t.Run("returns configured auth service", func(t *testing.T) {

		ctx := context.Background()
		appSettings := &etc.AppSettings{
			UserPortalIssuerUrl:    "https://login.authprovider.com",
			UserPortalClientId:     "client-id",
			UserPortalClientSecret: "client-secret",
			AppUrlBase:             "https://portal.test",
		}
		wantIssuerUrl := appSettings.UserPortalIssuerUrl + "/v2.0"

		httpClient := &http.Client{}
		randReader := &deterministicRandReader{t: t}
		jwtSigner := NewMockJwtSigner(t)
		payloadSigner := NewMockPayloadSigner(t)
		userRepo := NewMockUserRepo(t)
		jsonSerialiser := NewMockJsonSerialiser(t)

		wantEndpoint := oauth2.Endpoint{
			AuthURL: appSettings.UserPortalIssuerUrl,
		}
		wantVerifier := NewMockIdTokenVerifier(t)
		oidcProvider := NewMockOidcProvider(t)
		oidcProvider.EXPECT().Endpoint().Return(wantEndpoint)
		oidcProvider.EXPECT().Verifier(mock.MatchedBy(func(c *oidc.Config) bool {
			assert.Equal(t, c.ClientID, appSettings.UserPortalClientId)
			return true
		})).Return(wantVerifier)

		oidcProviderFactory := oidcProviderFactory{
			t:            t,
			buildReturns: buildOidcProviderResp{provider: oidcProvider},
		}

		service, err := NewAuthService(
			ctx,
			appSettings,
			httpClient,
			jsonSerialiser,
			randReader.ReadNext,
			jwtSigner,
			payloadSigner,
			oidcProviderFactory.Build,
			userRepo,
		)

		assert.Nil(t, err)
		assert.Equal(t, len(oidcProviderFactory.buildCalls), 1)
		gotBuildCall := oidcProviderFactory.buildCalls[0]
		assert.Equal(t, gotBuildCall.issuer, wantIssuerUrl)

		assert.Equal(t, service.appSettings, appSettings)
		assert.Equal(t, service.userRepo, userRepo)
		assert.Equal(t, service.jsonSerialiser, jsonSerialiser)
		assert.Equal(t, service.jwtSigner, jwtSigner)
		assert.Equal(t, service.payloadSigner, payloadSigner)
		assert.Equal(t, service.verifier, wantVerifier)

		gotConfig, ok := service.oauthClient.(*oauth2.Config)
		assert.Equal(t, ok, true)
		assert.Equal(t, gotConfig.ClientID, appSettings.UserPortalClientId)
		assert.Equal(t, gotConfig.ClientSecret, appSettings.UserPortalClientSecret)
		assert.Equal(t, gotConfig.RedirectURL, appSettings.AppUrlBase+"/sign-in-redirect")
		assert.Equal(t, gotConfig.Endpoint, wantEndpoint)
		wantScopes := []string{oidc.ScopeOpenID, "profile", "email", "offline_access"}
		assert.EqualValues(t, gotConfig.Scopes, wantScopes)
	})

	t.Run("handles errors returned by newOidcProvider func", func(t *testing.T) {
		ctx := context.Background()
		appSettings := &etc.AppSettings{
			UserPortalIssuerUrl:    "https://login.authprovider.com",
			UserPortalClientId:     "client-id",
			UserPortalClientSecret: "client-secret",
			AppUrlBase:             "https://portal.test",
		}

		wantError := errors.New("test build provider error")
		randReader := &deterministicRandReader{t: t}
		userRepo := NewMockUserRepo(t)
		oidcProviderFactory := oidcProviderFactory{
			t:            t,
			buildReturns: buildOidcProviderResp{err: wantError},
		}

		_, err := NewAuthService(
			ctx,
			appSettings,
			&http.Client{},
			NewMockJsonSerialiser(t),
			randReader.ReadNext,
			NewMockJwtSigner(t),
			NewMockPayloadSigner(t),
			oidcProviderFactory.Build,
			userRepo,
		)

		assert.EqualValues(t, err, wantError)
	})
}

func TestBuildSignInRedirectRequest(t *testing.T) {
	t.Parallel()
	t.Run("returns redirect request with security values correctly set", func(t *testing.T) {
		appSettings := &etc.AppSettings{
			OidcStateSecret:        []byte("very-secret-key"),
			UserPortalClientId:     "client-id",
			UserPortalClientSecret: "client-secret",
			AppUrlBase:             "https://my-test-app.com",
		}

		wantRequestedPath := "/some-endpoint"
		wantHost := "an-auth-portal.com"
		oAuthClient := &oauth2.Config{
			ClientID:     appSettings.UserPortalClientId,
			ClientSecret: appSettings.UserPortalClientSecret,
			RedirectURL:  appSettings.AppUrlBase + "/sign-in-redirect",
			Endpoint: oauth2.Endpoint{
				AuthURL: "https://" + wantHost,
			},
		}

		wantSignedState := "signed-state"

		capturedState := oidcState{}
		stringifiedState := []byte("state-string")
		jsonSerialiser := NewMockJsonSerialiser(t)
		jsonSerialiser.
			EXPECT().Marshal(mock.Anything).
			Run(func(v any) {
				if s, ok := v.(oidcState); ok {
					capturedState = s
				}
			}).
			Return(stringifiedState, nil)

		payloadSigner := NewMockPayloadSigner(t)
		payloadSigner.
			EXPECT().Sign(appSettings.OidcStateSecret, stringifiedState).
			Return(wantSignedState)

		randReader := &deterministicRandReader{
			t:        t,
			patterns: [][]byte{},
		}

		stateBytes := make([]byte, 32)
		nonceBytes := make([]byte, 32)
		codeVerifierBytes := make([]byte, 64)

		_, err := randReader.ReadPattern(stateBytes, []byte("state-value"))
		assert.Nil(t, err)

		_, err = randReader.ReadPattern(nonceBytes, []byte("nonce-value"))
		assert.Nil(t, err)

		_, err = randReader.ReadPattern(codeVerifierBytes, []byte("code-verifier-value"))
		assert.Nil(t, err)

		randReader.patterns = [][]byte{stateBytes, nonceBytes, codeVerifierBytes}

		wantState := base64.RawStdEncoding.EncodeToString(stateBytes)
		wantNonce := base64.RawStdEncoding.EncodeToString(nonceBytes)
		wantCodeVerifier := base64.RawStdEncoding.EncodeToString(codeVerifierBytes)

		challengeSum := sha256.Sum256([]byte(wantCodeVerifier))
		wantChallenge := base64.RawURLEncoding.EncodeToString(challengeSum[:])

		wantQueryParams := map[string]string{
			"code_challenge_method": "S256",
			"code_challenge":        wantChallenge,
			"state":                 wantState,
			"nonce":                 wantNonce,
			"response_type":         "code",
			"prompt":                "select_account",
		}

		service := &AuthService{
			appSettings:    appSettings,
			oauthClient:    oAuthClient,
			randRead:       randReader.ReadNext,
			payloadSigner:  payloadSigner,
			jsonSerialiser: jsonSerialiser,
		}

		gotRedirectRes, err := service.BuildSignInRedirectRequest(wantRequestedPath)
		assert.Nil(t, err)

		// Test url host and params
		gotUrl, err := url.Parse(gotRedirectRes.Url)
		assert.Nil(t, err)

		assert.Equal(t, gotUrl.Host, wantHost)
		gotQueryParams := gotUrl.Query()
		for k, v := range wantQueryParams {
			gotValue := gotQueryParams.Get(k)
			assert.Equal(t, gotValue, v)
		}

		assert.Equal(t, gotRedirectRes.SignedOidcState, wantSignedState)

		payloadSigner.AssertExpectations(t)

		assert.Equal(t, capturedState.State, wantState)
		assert.Equal(t, capturedState.Nonce, wantNonce)
		assert.Equal(t, capturedState.CodeVerifier, wantCodeVerifier)
		assert.Equal(t, capturedState.RequestedPath, wantRequestedPath)
	})

	t.Run("handles errors returned from generate random string", func(t *testing.T) {
		testData := []struct {
			wantErrMsg        string
			randReaderReturns []error
		}{
			{
				wantErrMsg: constants.ErrMsgFailedToGenerateOidcStateValue,
				randReaderReturns: []error{
					errors.New(constants.ErrMsgFailedToGenerateRandomString),
					nil,
					nil,
				},
			},
			{
				wantErrMsg: constants.ErrMsgFailedToGenerateOidcNonceValue,
				randReaderReturns: []error{
					nil,
					errors.New(constants.ErrMsgFailedToGenerateRandomString),
					nil,
				},
			},
			{
				wantErrMsg: constants.ErrMsgFailedToGenerateOidcCodeVerifierValue,
				randReaderReturns: []error{
					nil,
					nil,
					errors.New(constants.ErrMsgFailedToGenerateRandomString),
				},
			},
		}

		for _, td := range testData {

			randReader := &deterministicRandReader{
				t:       t,
				returns: td.randReaderReturns,
			}

			service := &AuthService{
				appSettings:   &etc.AppSettings{},
				oauthClient:   NewMockOAuthClient(t),
				randRead:      randReader.ReadNext,
				payloadSigner: NewMockPayloadSigner(t),
			}

			_, err := service.BuildSignInRedirectRequest("/")
			assert.Equal(t, err, errors.New(td.wantErrMsg))
		}
	})

	t.Run("handles json serialiser errors", func(t *testing.T) {
		wantErr := errors.New("test error")

		jsonSerialiser := NewMockJsonSerialiser(t)
		jsonSerialiser.EXPECT().Marshal(mock.Anything).Return(nil, wantErr)

		randReader := &deterministicRandReader{t: t}
		service := AuthService{
			appSettings:    &etc.AppSettings{},
			randRead:       randReader.ReadNext,
			jsonSerialiser: jsonSerialiser,
			payloadSigner:  NewMockPayloadSigner(t),
			oauthClient:    NewMockOAuthClient(t),
		}

		_, err := service.BuildSignInRedirectRequest("/")
		assert.EqualError(t, err, wantErr.Error())
	})
}

func TestBuildSignOutRedirectRequest(t *testing.T) {
	t.Parallel()

	wantHost := "user-portal-issuer"
	appSettings := &etc.AppSettings{
		UserPortalIssuerUrl: "https://" + wantHost,
		AppUrlBase:          "https://my-test-app",
	}

	wantPath := "/oauth2/v2.0/logout"
	wantRedirectUri := appSettings.AppUrlBase + "/signed-out"
	wantQueryParams := map[string]string{
		"post_logout_redirect_uri": wantRedirectUri,
	}

	service := &AuthService{appSettings: appSettings}
	rawUrl := service.BuildSignOutRedirectRequest()
	gotUrl, err := url.Parse(rawUrl)

	assert.Nil(t, err)
	assert.Equal(t, gotUrl.Host, wantHost)
	assert.Equal(t, gotUrl.Path, wantPath)
	gotQueryParams := gotUrl.Query()
	for k, v := range wantQueryParams {
		gotValue := gotQueryParams.Get(k)
		assert.Equal(t, gotValue, v)
	}
}

func TestAuthenticateUser(t *testing.T) {
	t.Parallel()
	t.Run("handles invalid oidc state", func(t *testing.T) {
		wantErrMsg := constants.ErrMsgInvalidOidcState

		ctx := context.Background()
		authCode := "an-auth-code"
		returnedStateValue := "original-state-value"
		signedOidcState := "signed-oidc-state"

		appSettings := &etc.AppSettings{
			OidcStateSecret: []byte("super-secret-secret"),
		}

		payloadSigner := NewMockPayloadSigner(t)
		payloadSigner.EXPECT().Verify(
			appSettings.OidcStateSecret,
			signedOidcState,
		).Return(nil, false)

		service := &AuthService{
			appSettings:   appSettings,
			payloadSigner: payloadSigner,
		}

		gotResp, err := service.AuthenticateUser(
			ctx,
			authCode,
			returnedStateValue,
			signedOidcState,
		)
		assert.Nil(t, gotResp)
		assert.EqualError(t, err, wantErrMsg)
	})

	t.Run("handles serialiser errors", func(t *testing.T) {
		wantErr := errors.New("test unmarshal error")

		ctx := context.Background()
		authCode := "an-auth-code"
		returnedStateValue := "original-state-value"
		signedOidcState := "signed-oidc-state"

		appSettings := &etc.AppSettings{
			OidcStateSecret: []byte("super-secret-secret"),
		}

		payload := []byte("oidc-state-payload")
		payloadSigner := NewMockPayloadSigner(t)
		payloadSigner.EXPECT().Verify(
			appSettings.OidcStateSecret,
			signedOidcState,
		).Return(payload, true)

		jsonSerialiser := NewMockJsonSerialiser(t)
		jsonSerialiser.EXPECT().Unmarshal(payload, mock.Anything).Return(wantErr)

		service := &AuthService{
			appSettings:    appSettings,
			payloadSigner:  payloadSigner,
			jsonSerialiser: jsonSerialiser,
		}

		gotResp, err := service.AuthenticateUser(
			ctx,
			authCode,
			returnedStateValue,
			signedOidcState,
		)
		assert.Nil(t, gotResp)
		assert.EqualError(t, err, wantErr.Error())
	})

	t.Run("validates persisted oidc state against state returned by the auth provider", func(t *testing.T) {
		wantErrMsg := constants.ErrMsgOidcStateValueMismatch

		ctx := context.Background()
		authCode := "an-auth-code"
		signedOidcState := "signed-oidc-state"

		wantOidcState := &oidcState{State: "want state"}
		returnedState := "incorrect state"

		appSettings := &etc.AppSettings{
			OidcStateSecret: []byte("super-secret-secret"),
		}

		payload := []byte("oidc-state-payload")
		payloadSigner := NewMockPayloadSigner(t)
		payloadSigner.EXPECT().Verify(
			appSettings.OidcStateSecret,
			signedOidcState,
		).Return(payload, true)

		jsonSerialiser := NewMockJsonSerialiser(t)
		jsonSerialiser.EXPECT().Unmarshal(payload, mock.Anything).
			Run(func(_ []byte, v any) {
				if persistedState, ok := v.(*oidcState); ok {
					persistedState.State = wantOidcState.State
				}
			}).
			Return(nil)

		service := &AuthService{
			appSettings:    appSettings,
			payloadSigner:  payloadSigner,
			jsonSerialiser: jsonSerialiser,
		}

		gotResp, err := service.AuthenticateUser(
			ctx,
			authCode,
			returnedState,
			signedOidcState,
		)
		assert.Nil(t, gotResp)
		assert.EqualError(t, err, wantErrMsg)
	})

	t.Run("handles errors returned when exchanging auth code for an id token", func(t *testing.T) {
		wantErr := errors.New("unable to exchange code for token")

		ctx := context.Background()
		authCode := "an-auth-code"
		signedOidcState := "signed-oidc-state"

		wantOidcState := &oidcState{State: "want state"}
		returnedState := wantOidcState.State

		appSettings := &etc.AppSettings{
			OidcStateSecret: []byte("super-secret-secret"),
		}

		payload := []byte("oidc-state-payload")
		payloadSigner := NewMockPayloadSigner(t)
		payloadSigner.EXPECT().Verify(
			appSettings.OidcStateSecret,
			signedOidcState,
		).Return(payload, true)

		jsonSerialiser := NewMockJsonSerialiser(t)
		jsonSerialiser.EXPECT().Unmarshal(payload, mock.Anything).
			Run(func(_ []byte, v any) {
				if persistedState, ok := v.(*oidcState); ok {
					persistedState.State = wantOidcState.State
				}
			}).
			Return(nil)

		oauthClient := NewMockOAuthClient(t)
		oauthClient.
			EXPECT().Exchange(ctx, authCode, mock.Anything).
			Return(nil, wantErr)

		service := &AuthService{
			appSettings:    appSettings,
			payloadSigner:  payloadSigner,
			jsonSerialiser: jsonSerialiser,
			oauthClient:    oauthClient,
		}

		gotResp, err := service.AuthenticateUser(
			ctx,
			authCode,
			returnedState,
			signedOidcState,
		)
		assert.Nil(t, gotResp)
		assert.EqualError(t, err, wantErr.Error())
	})

	t.Run("handles id token not being returned by the code exchange", func(t *testing.T) {
		wantErrMsg := constants.ErrMsgUnableToAccessIdToken

		ctx := context.Background()
		authCode := "an-auth-code"
		signedOidcState := "signed-oidc-state"

		wantOidcState := &oidcState{State: "want state"}
		returnedState := wantOidcState.State

		appSettings := &etc.AppSettings{
			OidcStateSecret: []byte("super-secret-secret"),
		}

		payload := []byte("oidc-state-payload")
		payloadSigner := NewMockPayloadSigner(t)
		payloadSigner.EXPECT().Verify(
			appSettings.OidcStateSecret,
			signedOidcState,
		).Return(payload, true)

		jsonSerialiser := NewMockJsonSerialiser(t)
		jsonSerialiser.EXPECT().Unmarshal(payload, mock.Anything).
			Run(func(_ []byte, v any) {
				if persistedState, ok := v.(*oidcState); ok {
					persistedState.State = wantOidcState.State
				}
			}).
			Return(nil)

		oauthToken := &oauth2.Token{}
		oauthClient := NewMockOAuthClient(t)
		oauthClient.
			EXPECT().Exchange(ctx, authCode, mock.Anything).
			Return(oauthToken, nil)

		service := &AuthService{
			appSettings:    appSettings,
			payloadSigner:  payloadSigner,
			jsonSerialiser: jsonSerialiser,
			oauthClient:    oauthClient,
		}

		gotResp, err := service.AuthenticateUser(
			ctx,
			authCode,
			returnedState,
			signedOidcState,
		)
		assert.Nil(t, gotResp)
		assert.EqualError(t, err, wantErrMsg)
	})

	t.Run("handles invalid id tokens", func(t *testing.T) {
		wantErr := errors.New("unable to verify id token")

		ctx := context.Background()
		authCode := "an-auth-code"
		signedOidcState := "signed-oidc-state"

		wantOidcState := &oidcState{State: "want state"}
		returnedState := wantOidcState.State

		appSettings := &etc.AppSettings{
			OidcStateSecret: []byte("super-secret-secret"),
		}

		payload := []byte("oidc-state-payload")
		payloadSigner := NewMockPayloadSigner(t)
		payloadSigner.EXPECT().Verify(
			appSettings.OidcStateSecret,
			signedOidcState,
		).Return(payload, true)

		jsonSerialiser := NewMockJsonSerialiser(t)
		jsonSerialiser.EXPECT().Unmarshal(payload, mock.Anything).
			Run(func(_ []byte, v any) {
				if persistedState, ok := v.(*oidcState); ok {
					persistedState.State = wantOidcState.State
				}
			}).
			Return(nil)

		idToken := "mock-id-token-string"
		oauthToken := &oauth2.Token{}
		oauthToken = oauthToken.WithExtra(map[string]any{
			"id_token": idToken,
		})

		oauthClient := NewMockOAuthClient(t)
		oauthClient.
			EXPECT().Exchange(ctx, authCode, mock.Anything).
			Return(oauthToken, nil)

		verifier := NewMockIdTokenVerifier(t)
		verifier.
			EXPECT().Verify(ctx, idToken).
			Return(nil, wantErr)

		service := &AuthService{
			appSettings:    appSettings,
			payloadSigner:  payloadSigner,
			jsonSerialiser: jsonSerialiser,
			oauthClient:    oauthClient,
			verifier:       verifier,
		}

		gotResp, err := service.AuthenticateUser(
			ctx,
			authCode,
			returnedState,
			signedOidcState,
		)
		assert.Nil(t, gotResp)
		assert.EqualError(t, err, wantErr.Error())
	})

	t.Run("handles errors returned when parsing claims", func(t *testing.T) {
		wantErr := errors.New("unable to parse claims")

		ctx := context.Background()
		authCode := "an-auth-code"
		signedOidcState := "signed-oidc-state"

		wantOidcState := &oidcState{State: "want state"}
		returnedState := wantOidcState.State

		appSettings := &etc.AppSettings{
			OidcStateSecret: []byte("super-secret-secret"),
		}

		payload := []byte("oidc-state-payload")
		payloadSigner := NewMockPayloadSigner(t)
		payloadSigner.EXPECT().Verify(
			appSettings.OidcStateSecret,
			signedOidcState,
		).Return(payload, true)

		jsonSerialiser := NewMockJsonSerialiser(t)
		jsonSerialiser.EXPECT().Unmarshal(payload, mock.Anything).
			Run(func(_ []byte, v any) {
				if persistedState, ok := v.(*oidcState); ok {
					persistedState.State = wantOidcState.State
				}
			}).
			Return(nil)

		idTokenString := "mock-id-token-string"
		oauthToken := &oauth2.Token{}
		oauthToken = oauthToken.WithExtra(map[string]any{
			"id_token": idTokenString,
		})

		oauthClient := NewMockOAuthClient(t)
		oauthClient.
			EXPECT().Exchange(ctx, authCode, mock.Anything).
			Return(oauthToken, nil)

		idToken := NewMockIdToken(t)
		verifier := NewMockIdTokenVerifier(t)
		verifier.
			EXPECT().Verify(ctx, idTokenString).
			Return(idToken, nil)

		idToken.
			EXPECT().Claims(mock.Anything).
			Return(wantErr)

		service := &AuthService{
			appSettings:    appSettings,
			payloadSigner:  payloadSigner,
			jsonSerialiser: jsonSerialiser,
			oauthClient:    oauthClient,
			verifier:       verifier,
		}

		gotResp, err := service.AuthenticateUser(
			ctx,
			authCode,
			returnedState,
			signedOidcState,
		)
		assert.Nil(t, gotResp)
		assert.EqualError(t, err, wantErr.Error())
	})

	t.Run("validates id token nonce against persisted oidc state", func(t *testing.T) {
		wantErr := errors.New(constants.ErrMsgOidcNonceValueMismatch)

		ctx := context.Background()
		authCode := "an-auth-code"
		signedOidcState := "signed-oidc-state"

		wantOidcState := &oidcState{State: "want state", Nonce: "want nonce"}
		returnedState := wantOidcState.State
		returnedClaims := portalTokenClaims{
			Nonce: "incorrect nonce",
		}

		appSettings := &etc.AppSettings{
			OidcStateSecret: []byte("super-secret-secret"),
		}

		payload := []byte("oidc-state-payload")
		payloadSigner := NewMockPayloadSigner(t)
		payloadSigner.EXPECT().Verify(
			appSettings.OidcStateSecret,
			signedOidcState,
		).Return(payload, true)

		jsonSerialiser := NewMockJsonSerialiser(t)
		jsonSerialiser.EXPECT().Unmarshal(payload, mock.Anything).
			Run(func(_ []byte, v any) {
				if persistedState, ok := v.(*oidcState); ok {
					persistedState.State = wantOidcState.State
					persistedState.Nonce = wantOidcState.Nonce
				}
			}).
			Return(nil)

		idTokenString := "mock-id-token-string"
		oauthToken := &oauth2.Token{}
		oauthToken = oauthToken.WithExtra(map[string]any{
			"id_token": idTokenString,
		})

		oauthClient := NewMockOAuthClient(t)
		oauthClient.
			EXPECT().Exchange(ctx, authCode, mock.Anything).
			Return(oauthToken, nil)

		idToken := NewMockIdToken(t)
		verifier := NewMockIdTokenVerifier(t)
		verifier.
			EXPECT().Verify(ctx, idTokenString).
			Return(idToken, nil)

		idToken.
			EXPECT().Claims(mock.Anything).
			Run(func(v any) {
				if claims, ok := v.(*portalTokenClaims); ok {
					claims.Nonce = returnedClaims.Nonce
				}
			}).
			Return(nil)

		service := &AuthService{
			appSettings:    appSettings,
			payloadSigner:  payloadSigner,
			jsonSerialiser: jsonSerialiser,
			oauthClient:    oauthClient,
			verifier:       verifier,
		}

		gotResp, err := service.AuthenticateUser(
			ctx,
			authCode,
			returnedState,
			signedOidcState,
		)
		assert.Nil(t, gotResp)
		assert.EqualError(t, err, wantErr.Error())
	})

	t.Run("handles upsert errors", func(t *testing.T) {
		wantErr := errors.New("some upsert error")

		ctx := context.Background()
		authCode := "an-auth-code"
		signedOidcState := "signed-oidc-state"

		wantOidcState := &oidcState{State: "want state", Nonce: "want nonce"}
		returnedState := wantOidcState.State
		returnedClaims := portalTokenClaims{
			Nonce:        wantOidcState.Nonce,
			Oid:          "want-oid",
			GivenName:    "want given name",
			FamilyName:   "want family name",
			DisplayName:  "want username",
			EmailAddress: "want email address",
		}

		appSettings := &etc.AppSettings{
			OidcStateSecret: []byte("super-secret-secret"),
		}

		payload := []byte("oidc-state-payload")
		payloadSigner := NewMockPayloadSigner(t)
		payloadSigner.EXPECT().Verify(
			appSettings.OidcStateSecret,
			signedOidcState,
		).Return(payload, true)

		jsonSerialiser := NewMockJsonSerialiser(t)
		jsonSerialiser.EXPECT().Unmarshal(payload, mock.Anything).
			Run(func(_ []byte, v any) {
				if persistedState, ok := v.(*oidcState); ok {
					persistedState.State = wantOidcState.State
					persistedState.Nonce = wantOidcState.Nonce
				}
			}).
			Return(nil)

		idTokenString := "mock-id-token-string"
		oauthToken := &oauth2.Token{}
		oauthToken = oauthToken.WithExtra(map[string]any{
			"id_token": idTokenString,
		})

		oauthClient := NewMockOAuthClient(t)
		oauthClient.
			EXPECT().Exchange(ctx, authCode, mock.Anything).
			Return(oauthToken, nil)

		idToken := NewMockIdToken(t)
		verifier := NewMockIdTokenVerifier(t)
		verifier.
			EXPECT().Verify(ctx, idTokenString).
			Return(idToken, nil)

		idToken.
			EXPECT().Claims(mock.Anything).
			Run(func(v any) {
				if claims, ok := v.(*portalTokenClaims); ok {
					claims.Nonce = returnedClaims.Nonce
					claims.Oid = returnedClaims.Oid
					claims.GivenName = returnedClaims.GivenName
					claims.FamilyName = returnedClaims.FamilyName
					claims.DisplayName = returnedClaims.DisplayName
					claims.EmailAddress = returnedClaims.EmailAddress
				}
			}).
			Return(nil)

		userRepo := NewMockUserRepo(t)
		userRepo.
			EXPECT().UpsertUser(
			ctx,
			returnedClaims.Oid,
			returnedClaims.GivenName,
			returnedClaims.FamilyName,
			returnedClaims.DisplayName,
			returnedClaims.EmailAddress,
		).
			Return(nil, wantErr)

		service := &AuthService{
			appSettings:    appSettings,
			payloadSigner:  payloadSigner,
			jsonSerialiser: jsonSerialiser,
			oauthClient:    oauthClient,
			verifier:       verifier,
			userRepo:       userRepo,
		}

		gotResp, err := service.AuthenticateUser(
			ctx,
			authCode,
			returnedState,
			signedOidcState,
		)
		assert.Nil(t, gotResp)
		assert.EqualError(t, err, wantErr.Error())
	})

	t.Run("handles errors returned when signing the app token", func(t *testing.T) {
		wantErr := errors.New("some sign error")

		ctx := context.Background()
		authCode := "an-auth-code"
		signedOidcState := "signed-oidc-state"

		wantOidcState := &oidcState{State: "want state", Nonce: "want nonce"}
		returnedState := wantOidcState.State
		returnedClaims := portalTokenClaims{
			Nonce:        wantOidcState.Nonce,
			Oid:          "want-oid",
			GivenName:    "want given name",
			FamilyName:   "want family name",
			DisplayName:  "want username",
			EmailAddress: "want email address",
		}

		upsertUserResult := &db.UserAndPermissions{
			User:                &entities.UsersModel{Id: mssql.UniqueIdentifier(uuid.New())},
			ResourcePermissions: []permissions.ResourcePermissionKey{},
			MiscPermissions:     []permissions.MiscPermissionKey{},
		}

		appSettings := &etc.AppSettings{
			OidcStateSecret: []byte("super-secret-secret"),
			AppJwtSecret:    []byte("app jwt secret"),
		}

		payload := []byte("oidc-state-payload")
		payloadSigner := NewMockPayloadSigner(t)
		payloadSigner.EXPECT().Verify(
			appSettings.OidcStateSecret,
			signedOidcState,
		).Return(payload, true)

		jsonSerialiser := NewMockJsonSerialiser(t)
		jsonSerialiser.EXPECT().Unmarshal(payload, mock.Anything).
			Run(func(_ []byte, v any) {
				if persistedState, ok := v.(*oidcState); ok {
					persistedState.State = wantOidcState.State
					persistedState.Nonce = wantOidcState.Nonce
				}
			}).
			Return(nil)

		idTokenString := "mock-id-token-string"
		oauthToken := &oauth2.Token{}
		oauthToken = oauthToken.WithExtra(map[string]any{
			"id_token": idTokenString,
		})

		oauthClient := NewMockOAuthClient(t)
		oauthClient.
			EXPECT().Exchange(ctx, authCode, mock.Anything).
			Return(oauthToken, nil)

		idToken := NewMockIdToken(t)
		verifier := NewMockIdTokenVerifier(t)
		verifier.
			EXPECT().Verify(ctx, idTokenString).
			Return(idToken, nil)

		idToken.
			EXPECT().Claims(mock.Anything).
			Run(func(v any) {
				if claims, ok := v.(*portalTokenClaims); ok {
					claims.Nonce = returnedClaims.Nonce
					claims.Oid = returnedClaims.Oid
					claims.GivenName = returnedClaims.GivenName
					claims.FamilyName = returnedClaims.FamilyName
					claims.DisplayName = returnedClaims.DisplayName
					claims.EmailAddress = returnedClaims.EmailAddress
				}
			}).
			Return(nil)

		userRepo := NewMockUserRepo(t)
		userRepo.
			EXPECT().UpsertUser(
			ctx,
			returnedClaims.Oid,
			returnedClaims.GivenName,
			returnedClaims.FamilyName,
			returnedClaims.DisplayName,
			returnedClaims.EmailAddress,
		).
			Return(upsertUserResult, nil)

		jwtSigner := NewMockJwtSigner(t)
		jwtSigner.
			EXPECT().Sign(mock.Anything, appSettings.AppJwtSecret).
			Return("", wantErr)

		service := &AuthService{
			appSettings:    appSettings,
			payloadSigner:  payloadSigner,
			jsonSerialiser: jsonSerialiser,
			oauthClient:    oauthClient,
			verifier:       verifier,
			userRepo:       userRepo,
			jwtSigner:      jwtSigner,
		}

		gotResp, err := service.AuthenticateUser(
			ctx,
			authCode,
			returnedState,
			signedOidcState,
		)
		assert.Nil(t, gotResp)
		assert.EqualError(t, err, wantErr.Error())
	})

	t.Run("returns valid response", func(t *testing.T) {
		ctx := context.Background()
		authCode := "an-auth-code"
		signedOidcState := "signed-oidc-state"
		idTokenString := "mock-id-token-string"

		wantOidcState := &oidcState{
			State:         "want state",
			Nonce:         "want nonce",
			RequestedPath: "want requested path",
		}
		returnedState := wantOidcState.State
		returnedClaims := portalTokenClaims{
			Nonce:        wantOidcState.Nonce,
			Oid:          "want-oid",
			GivenName:    "want given name",
			FamilyName:   "want family name",
			DisplayName:  "want username",
			EmailAddress: "want email address",
		}

		upsertUserResult := &db.UserAndPermissions{
			User: &entities.UsersModel{
				Id:           mssql.UniqueIdentifier(uuid.New()),
				Oid:          mssql.UniqueIdentifier(uuid.New()),
				EmailAddress: "upserted-user-email-address",
			},
			ResourcePermissions: []permissions.ResourcePermissionKey{permissions.ResourcePermissionKeyBusinessesCreateGlobal, permissions.ResourcePermissionKeyBusinessesDeleteRecord},
			MiscPermissions:     []permissions.MiscPermissionKey{permissions.MiscPermissionAssignSecurityRole},
		}
		wantSignedToken := "want-signed-token"
		wantPermissionsSet := permissions.NewPermissionsSet(upsertUserResult.ResourcePermissions, upsertUserResult.MiscPermissions)
		wantRoutePermissionsSet := permissions.NewRoutePermissionSet(wantPermissionsSet)

		wantAppTokenClaims := &AppClaims{
			IdToken:   idTokenString,
			UserId:    upsertUserResult.User.Id.String(),
			UserOid:   upsertUserResult.User.Oid.String(),
			UserEmail: upsertUserResult.User.EmailAddress,
		}
		var capturedToken *jwt.Token = nil

		appSettings := &etc.AppSettings{
			OidcStateSecret: []byte("super-secret-secret"),
			AppJwtSecret:    []byte("app jwt secret"),
		}

		payload := []byte("oidc-state-payload")
		payloadSigner := NewMockPayloadSigner(t)
		payloadSigner.EXPECT().Verify(
			appSettings.OidcStateSecret,
			signedOidcState,
		).Return(payload, true)

		jsonSerialiser := NewMockJsonSerialiser(t)
		jsonSerialiser.EXPECT().Unmarshal(payload, mock.Anything).
			Run(func(_ []byte, v any) {
				if persistedState, ok := v.(*oidcState); ok {
					persistedState.State = wantOidcState.State
					persistedState.Nonce = wantOidcState.Nonce
					persistedState.RequestedPath = wantOidcState.RequestedPath
				}
			}).
			Return(nil)

		oauthToken := &oauth2.Token{}
		oauthToken = oauthToken.WithExtra(map[string]any{
			"id_token": idTokenString,
		})

		oauthClient := NewMockOAuthClient(t)
		oauthClient.
			EXPECT().Exchange(ctx, authCode, mock.Anything).
			Return(oauthToken, nil)

		idToken := NewMockIdToken(t)
		verifier := NewMockIdTokenVerifier(t)
		verifier.
			EXPECT().Verify(ctx, idTokenString).
			Return(idToken, nil)

		idToken.
			EXPECT().Claims(mock.Anything).
			Run(func(v any) {
				if claims, ok := v.(*portalTokenClaims); ok {
					claims.Nonce = returnedClaims.Nonce
					claims.Oid = returnedClaims.Oid
					claims.GivenName = returnedClaims.GivenName
					claims.FamilyName = returnedClaims.FamilyName
					claims.DisplayName = returnedClaims.DisplayName
					claims.EmailAddress = returnedClaims.EmailAddress
				}
			}).
			Return(nil)

		userRepo := NewMockUserRepo(t)
		userRepo.
			EXPECT().UpsertUser(
			ctx,
			returnedClaims.Oid,
			returnedClaims.GivenName,
			returnedClaims.FamilyName,
			returnedClaims.DisplayName,
			returnedClaims.EmailAddress,
		).
			Return(upsertUserResult, nil)

		jwtSigner := NewMockJwtSigner(t)
		jwtSigner.
			EXPECT().Sign(mock.Anything, appSettings.AppJwtSecret).
			Run(func(token *jwt.Token, privateKey []byte) {
				capturedToken = token
			}).
			Return(wantSignedToken, nil)

		service := &AuthService{
			appSettings:    appSettings,
			payloadSigner:  payloadSigner,
			jsonSerialiser: jsonSerialiser,
			oauthClient:    oauthClient,
			verifier:       verifier,
			userRepo:       userRepo,
			jwtSigner:      jwtSigner,
		}

		gotResp, err := service.AuthenticateUser(
			ctx,
			authCode,
			returnedState,
			signedOidcState,
		)
		assert.Nil(t, err)
		assert.Equal(t, wantOidcState.RequestedPath, gotResp.RequestedPath)

		gotAppClaims, ok := capturedToken.Claims.(AppClaims)
		assert.Equal(t, true, ok)
		assert.Equal(t, wantAppTokenClaims.IdToken, gotAppClaims.IdToken)
		assert.Equal(t, wantAppTokenClaims.UserId, gotAppClaims.UserId)
		assert.Equal(t, wantAppTokenClaims.UserOid, gotAppClaims.UserOid)
		assert.Equal(t, wantAppTokenClaims.UserEmail, gotAppClaims.UserEmail)
		assert.True(t, wantPermissionsSet.Equals(gotAppClaims.Permissions))
		assert.True(t, wantRoutePermissionsSet.Equals(gotAppClaims.RoutePermissions))
	})
}

func TestParseUserJwtCookie(t *testing.T) {
	t.Run("handles parsing errors", func(t *testing.T) {
		wantError := errors.New("failed to parse claims")
		jwtToken := "some-token"

		jwtSigner := NewMockJwtSigner(t)
		jwtSigner.
			EXPECT().ParseWithClaims(
			jwtToken,
			mock.Anything,
			mock.Anything,
			mock.Anything,
		).
			Return(nil, wantError)

		service := &AuthService{
			jwtSigner: jwtSigner,
		}

		claims, err := service.ParseUserJwtCookie(jwtToken)
		assert.Nil(t, claims)
		assert.EqualError(t, err, wantError.Error())
	})

	t.Run("returns app jwt secret in the key func", func(t *testing.T) {
		appSettings := &etc.AppSettings{
			AppJwtSecret: []byte("want-app-jwt-secret"),
		}
		var capturedKeyFuncVal any = nil
		var capturedKeyFuncErr error = nil

		wantAppClaims := AppClaims{
			IssuedAt:         jwt.NewNumericDate(time.Now()),
			ExpiresAt:        jwt.NewNumericDate(time.Now()),
			RefreshAt:        jwt.NewNumericDate(time.Now()),
			IdToken:          "want-id-token",
			UserId:           "want-user-id",
			UserOid:          "want-user-oid",
			UserEmail:        "want-user-email",
			UserDisplayName:  "want-user-display-name",
			Permissions:      permissions.PermissionsSet{Version: "test version"},
			RoutePermissions: permissions.RoutePermissionSet{Version: "test version"},
		}
		jwtToken := createJwt(t, wantAppClaims, appSettings.AppJwtSecret)

		jwtSigner := NewMockJwtSigner(t)
		jwtSigner.EXPECT().ParseWithClaims(
			jwtToken,
			mock.Anything,
			mock.Anything,
			mock.Anything,
		).Run(func(_ string, claims jwt.Claims, keyFunc jwt.Keyfunc, _ ...jwt.ParserOption) {
			capturedKeyFuncVal, capturedKeyFuncErr = keyFunc(nil)
			if claims, ok := claims.(*AppClaims); ok {
				claims.IssuedAt = wantAppClaims.IssuedAt
				claims.ExpiresAt = wantAppClaims.ExpiresAt
				claims.RefreshAt = wantAppClaims.RefreshAt
				claims.IdToken = wantAppClaims.IdToken
				claims.UserId = wantAppClaims.UserId
				claims.UserOid = wantAppClaims.UserOid
				claims.UserEmail = wantAppClaims.UserEmail
				claims.UserDisplayName = wantAppClaims.UserDisplayName
				claims.Permissions = wantAppClaims.Permissions
				claims.RoutePermissions = wantAppClaims.RoutePermissions
			}
		}).Return(nil, nil)

		service := &AuthService{
			appSettings: appSettings,
			jwtSigner:   jwtSigner,
		}

		_, err := service.ParseUserJwtCookie(jwtToken)
		assert.Nil(t, err)
		assert.Nil(t, capturedKeyFuncErr)
		assert.Equal(t, capturedKeyFuncVal, appSettings.AppJwtSecret)
	})

	t.Run("returns errors if any claims are empty", func(t *testing.T) {
		testData := []struct {
			claims         AppClaims
			expectedErrMsg string
		}{
			{
				claims: AppClaims{
					ExpiresAt:        jwt.NewNumericDate(time.Now()),
					RefreshAt:        jwt.NewNumericDate(time.Now()),
					IdToken:          "want-id-token",
					UserId:           "want-user-id",
					UserOid:          "want-user-oid",
					UserEmail:        "want-user-email",
					UserDisplayName:  "want-user-display-name",
					Permissions:      permissions.PermissionsSet{Version: "test version"},
					RoutePermissions: permissions.RoutePermissionSet{Version: "test version"},
				},
				expectedErrMsg: constants.ErrMsgParseAppJwtErrUnableToReadIssuedAtTime,
			},
			{
				claims: AppClaims{
					IssuedAt:         jwt.NewNumericDate(time.Now()),
					RefreshAt:        jwt.NewNumericDate(time.Now()),
					IdToken:          "want-id-token",
					UserId:           "want-user-id",
					UserOid:          "want-user-oid",
					UserEmail:        "want-user-email",
					UserDisplayName:  "want-user-display-name",
					Permissions:      permissions.PermissionsSet{Version: "test version"},
					RoutePermissions: permissions.RoutePermissionSet{Version: "test version"},
				},
				expectedErrMsg: constants.ErrMsgParseAppJwtErrUnableToReadExpiresAtTime,
			},
			{
				claims: AppClaims{
					IssuedAt:         jwt.NewNumericDate(time.Now()),
					ExpiresAt:        jwt.NewNumericDate(time.Now()),
					IdToken:          "want-id-token",
					UserId:           "want-user-id",
					UserOid:          "want-user-oid",
					UserEmail:        "want-user-email",
					UserDisplayName:  "want-user-display-name",
					Permissions:      permissions.PermissionsSet{Version: "test version"},
					RoutePermissions: permissions.RoutePermissionSet{Version: "test version"},
				},
				expectedErrMsg: constants.ErrMsgParseAppJwtErrUnableToReadRefreshAtTime,
			},
			{
				claims: AppClaims{
					IssuedAt:         jwt.NewNumericDate(time.Now()),
					ExpiresAt:        jwt.NewNumericDate(time.Now()),
					RefreshAt:        jwt.NewNumericDate(time.Now()),
					UserId:           "want-user-id",
					UserOid:          "want-user-oid",
					UserEmail:        "want-user-email",
					UserDisplayName:  "want-user-display-name",
					Permissions:      permissions.PermissionsSet{Version: "test version"},
					RoutePermissions: permissions.RoutePermissionSet{Version: "test version"},
				},
				expectedErrMsg: constants.ErrMsgParseAppJwtErrUnableToReadIdToken,
			},
			{
				claims: AppClaims{
					IssuedAt:         jwt.NewNumericDate(time.Now()),
					ExpiresAt:        jwt.NewNumericDate(time.Now()),
					RefreshAt:        jwt.NewNumericDate(time.Now()),
					IdToken:          "want-id-token",
					UserOid:          "want-user-oid",
					UserEmail:        "want-user-email",
					UserDisplayName:  "want-user-display-name",
					Permissions:      permissions.PermissionsSet{Version: "test version"},
					RoutePermissions: permissions.RoutePermissionSet{Version: "test version"},
				},
				expectedErrMsg: constants.ErrMsgParseAppJwtErrUnableToReadUserId,
			},
			{
				claims: AppClaims{
					IssuedAt:         jwt.NewNumericDate(time.Now()),
					ExpiresAt:        jwt.NewNumericDate(time.Now()),
					RefreshAt:        jwt.NewNumericDate(time.Now()),
					IdToken:          "want-id-token",
					UserId:           "want-user-id",
					UserEmail:        "want-user-email",
					UserDisplayName:  "want-user-display-name",
					Permissions:      permissions.PermissionsSet{Version: "test version"},
					RoutePermissions: permissions.RoutePermissionSet{Version: "test version"},
				},
				expectedErrMsg: constants.ErrMsgParseAppJwtErrUnableToReadUserOid,
			},
			{
				claims: AppClaims{
					IssuedAt:         jwt.NewNumericDate(time.Now()),
					ExpiresAt:        jwt.NewNumericDate(time.Now()),
					RefreshAt:        jwt.NewNumericDate(time.Now()),
					IdToken:          "want-id-token",
					UserId:           "want-user-id",
					UserOid:          "want-user-oid",
					UserDisplayName:  "want-user-display-name",
					Permissions:      permissions.PermissionsSet{Version: "test version"},
					RoutePermissions: permissions.RoutePermissionSet{Version: "test version"},
				},
				expectedErrMsg: constants.ErrMsgParseAppJwtErrUnableToReadUserEmail,
			},
			{
				claims: AppClaims{
					IssuedAt:         jwt.NewNumericDate(time.Now()),
					ExpiresAt:        jwt.NewNumericDate(time.Now()),
					RefreshAt:        jwt.NewNumericDate(time.Now()),
					IdToken:          "want-id-token",
					UserId:           "want-user-id",
					UserOid:          "want-user-oid",
					UserEmail:        "want-user-email",
					Permissions:      permissions.PermissionsSet{Version: "test version"},
					RoutePermissions: permissions.RoutePermissionSet{Version: "test version"},
				},
				expectedErrMsg: constants.ErrMsgParseAppJwtErrUnableToReadUserDisplayName,
			},
			{
				claims: AppClaims{
					IssuedAt:         jwt.NewNumericDate(time.Now()),
					ExpiresAt:        jwt.NewNumericDate(time.Now()),
					RefreshAt:        jwt.NewNumericDate(time.Now()),
					IdToken:          "want-id-token",
					UserId:           "want-user-id",
					UserOid:          "want-user-oid",
					UserEmail:        "want-user-email",
					UserDisplayName:  "want-user-display-name",
					RoutePermissions: permissions.RoutePermissionSet{Version: "test version"},
				},
				expectedErrMsg: constants.ErrMsgParseAppJwtErrUnableToReadPermissions,
			},
			{
				claims: AppClaims{
					IssuedAt:        jwt.NewNumericDate(time.Now()),
					ExpiresAt:       jwt.NewNumericDate(time.Now()),
					RefreshAt:       jwt.NewNumericDate(time.Now()),
					IdToken:         "want-id-token",
					UserId:          "want-user-id",
					UserOid:         "want-user-oid",
					UserEmail:       "want-user-email",
					UserDisplayName: "want-user-display-name",
					Permissions:     permissions.PermissionsSet{Version: "test version"},
				},
				expectedErrMsg: constants.ErrMsgParseAppJwtErrUnableToReadRoutePermissions,
			},
		}

		for _, td := range testData {
			appSettings := &etc.AppSettings{
				AppJwtSecret: []byte("want-app-jwt-secret"),
			}

			jwtToken := createJwt(t, td.claims, appSettings.AppJwtSecret)

			jwtSigner := NewMockJwtSigner(t)
			jwtSigner.EXPECT().ParseWithClaims(
				jwtToken,
				mock.Anything,
				mock.Anything,
				mock.Anything,
			).Run(func(_ string, claims jwt.Claims, keyFunc jwt.Keyfunc, _ ...jwt.ParserOption) {
				if claims, ok := claims.(*AppClaims); ok {
					claims.IssuedAt = td.claims.IssuedAt
					claims.ExpiresAt = td.claims.ExpiresAt
					claims.RefreshAt = td.claims.RefreshAt
					claims.IdToken = td.claims.IdToken
					claims.UserId = td.claims.UserId
					claims.UserOid = td.claims.UserOid
					claims.UserEmail = td.claims.UserEmail
					claims.UserDisplayName = td.claims.UserDisplayName
					claims.Permissions = td.claims.Permissions
					claims.RoutePermissions = td.claims.RoutePermissions
				}
			}).Return(nil, nil)

			service := &AuthService{
				appSettings: appSettings,
				jwtSigner:   jwtSigner,
			}

			claims, err := service.ParseUserJwtCookie(jwtToken)
			assert.Nil(t, claims)
			assert.EqualError(t, err, td.expectedErrMsg)
		}
	})

	t.Run("returns claims from the JWT", func(t *testing.T) {
		appSettings := &etc.AppSettings{
			AppJwtSecret: []byte("want-app-jwt-secret"),
		}

		wantAppClaims := AppClaims{
			IssuedAt:         jwt.NewNumericDate(time.Now()),
			ExpiresAt:        jwt.NewNumericDate(time.Now()),
			RefreshAt:        jwt.NewNumericDate(time.Now()),
			IdToken:          "want-id-token",
			UserId:           "want-user-id",
			UserOid:          "want-user-oid",
			UserEmail:        "want-user-email",
			UserDisplayName:  "want-user-display-name",
			Permissions:      permissions.PermissionsSet{Version: "test version"},
			RoutePermissions: permissions.RoutePermissionSet{Version: "test version"},
		}
		jwtToken := createJwt(t, wantAppClaims, appSettings.AppJwtSecret)

		jwtSigner := NewMockJwtSigner(t)
		jwtSigner.EXPECT().ParseWithClaims(
			jwtToken,
			mock.Anything,
			mock.Anything,
			mock.Anything,
		).Run(func(_ string, claims jwt.Claims, keyFunc jwt.Keyfunc, _ ...jwt.ParserOption) {
			if claims, ok := claims.(*AppClaims); ok {
				claims.IssuedAt = wantAppClaims.IssuedAt
				claims.ExpiresAt = wantAppClaims.ExpiresAt
				claims.RefreshAt = wantAppClaims.RefreshAt
				claims.IdToken = wantAppClaims.IdToken
				claims.UserId = wantAppClaims.UserId
				claims.UserOid = wantAppClaims.UserOid
				claims.UserEmail = wantAppClaims.UserEmail
				claims.UserDisplayName = wantAppClaims.UserDisplayName
				claims.Permissions = wantAppClaims.Permissions
				claims.RoutePermissions = wantAppClaims.RoutePermissions
			}
		}).Return(nil, nil)

		service := &AuthService{
			appSettings: appSettings,
			jwtSigner:   jwtSigner,
		}

		claims, err := service.ParseUserJwtCookie(jwtToken)
		require.Nil(t, err)
		assert.Equal(t, wantAppClaims.IdToken, claims.IdToken)
		assert.Equal(t, wantAppClaims.UserId, claims.UserId)
		assert.Equal(t, wantAppClaims.UserOid, claims.UserOid)
		assert.Equal(t, wantAppClaims.UserEmail, claims.UserEmail)
		assert.Equal(t, wantAppClaims.UserDisplayName, claims.UserDisplayName)
	})
}

func TestRefreshCookie(t *testing.T) {
	testOriginalPermissionsSet := permissions.NewPermissionsSet(
		[]permissions.ResourcePermissionKey{
			permissions.ResourcePermissionKeyBusinessesCreateGlobal,
			permissions.ResourcePermissionKeyUsersReadGlobal,
		},
		[]permissions.MiscPermissionKey{
			permissions.MiscPermissionAssignSecurityRole,
		},
	)

	claimsToRefresh := &AppClaims{
		IssuedAt:         jwt.NewNumericDate(time.Now().Add(time.Hour * -2)),
		RefreshAt:        jwt.NewNumericDate(time.Now().Add(time.Hour * -1)),
		ExpiresAt:        jwt.NewNumericDate(time.Now().Add(time.Hour * 1)),
		IdToken:          "old-token",
		UserId:           "some-user-id",
		UserOid:          "some-user-oid",
		UserEmail:        "some@email.com",
		UserDisplayName:  "Test User Display Name",
		Permissions:      testOriginalPermissionsSet,
		RoutePermissions: permissions.NewRoutePermissionSet(testOriginalPermissionsSet),
	}

	testAppSettings := &etc.AppSettings{
		AppJwtSecret: []byte("app jwt secret"),
	}

	testFetchUserWithPermisisonsResponse := &db.UserAndPermissions{
		User: &entities.UsersModel{
			Id:           mssql.UniqueIdentifier(uuid.New()),
			Oid:          mssql.UniqueIdentifier(uuid.New()),
			EmailAddress: "refreshed-user-email-address",
			DisplayName:  "Refreshed Display Name",
		},
		ResourcePermissions: []permissions.ResourcePermissionKey{
			permissions.ResourcePermissionKeyBusinessesCreateGlobal,
		},
		MiscPermissions: []permissions.MiscPermissionKey{
			permissions.MiscPermissionAssignSecurityRole,
		},
	}

	testNewPermissionsSet := permissions.NewPermissionsSet(
		testFetchUserWithPermisisonsResponse.ResourcePermissions,
		testFetchUserWithPermisisonsResponse.MiscPermissions,
	)
	testNewRoutePermissions := permissions.NewRoutePermissionSet(testNewPermissionsSet)

	require.False(t, testOriginalPermissionsSet.Equals(testNewPermissionsSet), "original permissions set must not equal the new permissions set")
	require.False(t, claimsToRefresh.RoutePermissions.Equals(testNewRoutePermissions), "original route permissions must not equal the new route permissions")

	t.Run("handles errors when fetching the user and permissons", func(t *testing.T) {
		wantErr := errors.New("fetch user with permissions err")

		ctx := context.Background()

		userRepo := NewMockUserRepo(t)
		userRepo.
			EXPECT().FetchUserWithPermissions(ctx, claimsToRefresh.UserId).
			Return(nil, wantErr)

		service := &AuthService{
			appSettings: testAppSettings,
			userRepo:    userRepo,
		}

		gotResp, err := service.RefreshCookie(
			ctx,
			claimsToRefresh,
		)
		assert.Nil(t, gotResp)
		assert.EqualError(t, err, wantErr.Error())
	})

	t.Run("handles errors when signing the jwt token", func(t *testing.T) {
		wantErr := errors.New("token signing error")

		ctx := context.Background()

		userRepo := NewMockUserRepo(t)
		userRepo.
			EXPECT().FetchUserWithPermissions(ctx, claimsToRefresh.UserId).
			Return(testFetchUserWithPermisisonsResponse, nil)

		jwtSigner := NewMockJwtSigner(t)
		jwtSigner.
			EXPECT().Sign(mock.Anything, testAppSettings.AppJwtSecret).
			Maybe().
			Return("", wantErr)

		service := &AuthService{
			appSettings: testAppSettings,
			userRepo:    userRepo,
			jwtSigner:   jwtSigner,
		}

		gotResp, err := service.RefreshCookie(
			ctx,
			claimsToRefresh,
		)
		assert.Nil(t, gotResp)
		assert.EqualError(t, err, wantErr.Error())
	})

	t.Run("returns valid response when no errors", func(t *testing.T) {
		wantTokenString := "want token string"
		ctx := context.Background()

		userRepo := NewMockUserRepo(t)
		userRepo.
			EXPECT().FetchUserWithPermissions(ctx, claimsToRefresh.UserId).
			Return(testFetchUserWithPermisisonsResponse, nil)

		jwtSigner := NewMockJwtSigner(t)
		jwtSigner.
			EXPECT().Sign(mock.Anything, testAppSettings.AppJwtSecret).
			Maybe().
			Return(wantTokenString, nil)

		service := &AuthService{
			appSettings: testAppSettings,
			userRepo:    userRepo,
			jwtSigner:   jwtSigner,
		}

		gotResp, err := service.RefreshCookie(
			ctx,
			claimsToRefresh,
		)
		require.NoError(t, err)
		require.NotNil(t, gotResp)

		assert.Equal(t, claimsToRefresh.Subject, gotResp.Claims.Subject)
		assert.Equal(t, claimsToRefresh.IssuedAt, gotResp.Claims.IssuedAt)
		assert.Equal(t, claimsToRefresh.ExpiresAt, gotResp.Claims.ExpiresAt)
		assert.Greater(t, gotResp.Claims.RefreshAt.Time, time.Now())
		assert.Equal(t, claimsToRefresh.IdToken, gotResp.Claims.IdToken)
		assert.Equal(t, claimsToRefresh.UserId, gotResp.Claims.UserId)
		assert.Equal(t, claimsToRefresh.UserOid, gotResp.Claims.UserOid)
		assert.Equal(t, testFetchUserWithPermisisonsResponse.User.EmailAddress, gotResp.Claims.UserEmail)
		assert.Equal(t, testFetchUserWithPermisisonsResponse.User.DisplayName, gotResp.Claims.UserDisplayName)
		assert.True(t, testNewPermissionsSet.Equals(gotResp.Claims.Permissions))
		assert.True(t, testNewRoutePermissions.Equals(gotResp.Claims.RoutePermissions))
	})
}

type buildOidcProviderArgs struct {
	ctx    context.Context
	issuer string
}

type buildOidcProviderResp struct {
	provider OidcProvider
	err      error
}

type oidcProviderFactory struct {
	t            testing.TB
	buildCalls   []buildOidcProviderArgs
	buildReturns buildOidcProviderResp
}

func (m *oidcProviderFactory) Build(
	ctx context.Context,
	issuer string,
) (OidcProvider, error) {
	m.t.Helper()

	m.buildCalls = append(m.buildCalls, buildOidcProviderArgs{
		ctx:    ctx,
		issuer: issuer,
	})
	return m.buildReturns.provider, m.buildReturns.err
}

type deterministicRandReader struct {
	t         testing.TB
	callCount int
	patterns  [][]byte
	returns   []error
}

// ReadNext fills bytes with looping patterns in sequence
func (m *deterministicRandReader) ReadNext(bytes []byte) (n int, err error) {
	m.t.Helper()

	nextPattern := []byte("abcdefg")
	if len(m.patterns) > 0 {
		nextPattern = m.patterns[m.callCount%len(m.patterns)]
	}

	if len(m.returns) > 0 {
		err = m.returns[m.callCount%len(m.returns)]
	}

	m.callCount = m.callCount + 1
	if err != nil {
		return 0, err
	}

	return m.ReadPattern(bytes, nextPattern)
}

// Read pattern fills bytes with the looping pattern
func (m *deterministicRandReader) ReadPattern(bytes []byte, pattern []byte) (n int, err error) {
	plen := len(pattern)

	var i int
	for i = range bytes {
		bytes[i] = pattern[i%plen]
	}
	return i + 1, nil
}

func createJwt(t *testing.T, claims AppClaims, secret []byte) string {
	t.Helper()

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	s, err := token.SignedString(secret)
	require.NoError(t, err)

	return s
}
