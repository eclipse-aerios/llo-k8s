package aerosauth

import "net/http"

type AuthInterceptor struct {
	core    http.RoundTripper
	authSvc *AuthSvc
}

func NewAuthHttpClient(authSvc *AuthSvc) *http.Client {
	return &http.Client{
		Transport: &AuthInterceptor{
			core:    http.DefaultTransport,
			authSvc: authSvc,
		},
	}
}

func (i *AuthInterceptor) RoundTrip(req *http.Request) (*http.Response, error) {

	// Modify before the request is sent
	accessToken, err := i.authSvc.GetAuthToken()
	if err != nil {
		return nil, err
	}
	// Set the Authorization header with the valid token
	req.Header.Set("Authorization", "Bearer "+accessToken)

	// Send the request using the DefaultTransport
	return i.core.RoundTrip(req)
}
