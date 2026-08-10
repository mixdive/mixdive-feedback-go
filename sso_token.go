package mixdivefeedback

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims is the payload of an SSO token. UserId identifies the visitor and
// is the only claim the portal requires; Username and PhotoUrl let it show
// a name and avatar without asking for them. The registered claims carry
// the same user id in Subject, plus the issue and expiry times.
type Claims struct {
	UserId   string `json:"userId"`
	Username string `json:"username"`
	PhotoUrl string `json:"photoUrl"`
	jwt.RegisteredClaims
} //@name MixdiveFeedbackClaims

// CustomSSOToken mints an HS256 JWT that logs userId into the portal,
// valid for ttl from now. Sign it on your server and hand it to the
// visitor's browser — it is a bearer credential, so keep ttl as short as
// the flow allows and mint a fresh token per visit rather than caching one.
//
// username and photoUrl are optional; empty values simply leave the portal
// without a display name or avatar for this user.
func (c *Client) CustomSSOToken(userId, username, photoUrl string, ttl time.Duration) (string, error) {
	now := time.Now()

	claims := Claims{
		UserId:   userId,
		Username: username,
		PhotoUrl: photoUrl,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "mixdive",
			Subject:   userId,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(c.ssoSecret))
}
