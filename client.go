package mixdivefeedback

import "strings"

// Client mints SSO tokens for a Mixdive feedback portal. It is stateless
// and safe for concurrent use — build one at startup and share it.
type Client struct {
	// serverUrl is the base URL of the portal these tokens are for.
	// Minting a token needs only the secret, and the portal hands your
	// login endpoint the URL to return to (callback_url), so nothing in
	// this SDK reads serverUrl today. It is part of the Client so one
	// Client means one portal, and so portal API calls can be added later
	// without changing this signature.
	serverUrl string
	ssoSecret string
}

// New creates a Client. serverUrl is the base URL of your Mixdive feedback
// portal (for example "https://feedback.example.com"), and may be empty if
// you only mint tokens; ssoSecret is the portal's shared JWT secret, found
// under Settings → Portal in the Console.
func New(serverUrl, ssoSecret string) *Client {
	return &Client{
		serverUrl: strings.TrimRight(serverUrl, "/"),
		ssoSecret: ssoSecret,
	}
}
