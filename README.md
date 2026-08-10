# mixdive-feedback-go

Official Go SDK for the [Mixdive](https://mixdive.com) feedback platform —
self-hosted feedback intelligence with an embedded customer portal. This SDK
mints the SSO token that signs one of your users into the portal without
asking them to log in again.

```
go get github.com/mixdive/mixdive-feedback-go
```

> Looking for **Mixdive** itself — the self-hosted product analytics? That's
> a separate product with its own SDK:
> [`github.com/mixdive/mixdive-go`](https://github.com/mixdive/mixdive-go).
> The two are independent and can be used side by side.

## Quick start

Enable custom authentication under **Settings → Portal** in your Mixdive
Console, copy the JWT secret, and point the portal's auth URL at a login
endpoint in your application. Then:

```go
package main

import (
	"time"

	"github.com/mixdive/mixdive-feedback-go"
)

func main() {
	feedback := mixdivefeedback.New("https://feedback.example.com", ssoSecret)

	// Your user is already signed in to your app — hand them a token.
	token, err := feedback.CustomSSOToken(
		user.Id,        // required: your own user id
		user.Username,  // optional: shown in the portal
		user.PhotoUrl,  // optional: their avatar
		time.Hour,      // how long the token stays valid
	)
	if err != nil {
		// ...
	}
	_ = token
}
```

## The handoff

The portal starts the flow, not your app:

1. A visitor clicks sign-in in the portal. The portal sends them to the auth
   URL you configured, with `?callback_url=<where to come back to>`.
2. Your login endpoint authenticates them however it normally does, mints a
   token with `CustomSSOToken`, and redirects the browser back to
   `callback_url` with `?auth.custom=<token>` appended.
3. The portal exchanges that token for its own session cookie and
   provisions or updates the user.

Your endpoint is given the URL to return to, which is why `serverUrl` may be
empty if all you do is mint tokens.

## The token

An HS256 JWT signed with your portal's shared secret, carrying:

| Claim | Means |
|---|---|
| `userId` / `sub` | your user id — the only required claim, and the key the portal provisions the user under |
| `username` | display name in the portal, if you have one |
| `photoUrl` | avatar URL, if you have one |
| `iss` | always `mixdive` |
| `iat` / `nbf` / `exp` | issued-at, not-before, and now + your `ttl` |

Sending the same `userId` again updates that user rather than creating a
second one, so username and photo changes flow through on the next sign-in.

## Semantics worth knowing

- **It's a bearer credential.** Anyone holding the token is that user until
  it expires. Mint one per visit, keep the `ttl` short (an hour is plenty
  for a redirect handoff), and never put the secret in client-side code.
- **Sign server-side only.** The secret is shared with your portal; a
  browser or mobile app must never hold it.
- **Stateless and concurrent-safe.** `Client` makes no network calls and
  holds no state — build one at startup and share it across goroutines.
- **User ids are yours.** Mixdive provisions the portal user under the id
  you send, so pass the same stable id you use in your own system.

## License

Apache-2.0.
