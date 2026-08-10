// Package mixdivefeedback is the official Go SDK for the Mixdive feedback
// platform: mint the SSO token that logs one of your users into your
// embedded feedback portal without them signing in again.
//
// Your application already knows who the visitor is. Create a Client with
// the shared secret from the portal's Console, hand the visitor a token,
// and the portal exchanges it for its own session:
//
//	feedback := mixdivefeedback.New("https://feedback.example.com", ssoSecret)
//
//	token, err := feedback.CustomSSOToken(user.Id, user.Username, user.PhotoUrl, time.Hour)
//
// The token is an HS256 JWT signed with that secret, carrying the user id
// (as both sub and userId), the username and the photo URL. Only the user
// id is required by the portal; the rest fill in the avatar and display
// name so the visitor is not asked for them.
//
// Pick a ttl as short as your flow allows — the token is a bearer
// credential from the moment it leaves your server. Mint one per visit
// rather than caching it.
//
// This package is the feedback platform's SDK only. Mixdive itself — the
// self-hosted product analytics — is a separate product with its own SDK,
// package mixdive in github.com/mixdive/mixdive-go; the two are independent
// and can be used side by side.
package mixdivefeedback
