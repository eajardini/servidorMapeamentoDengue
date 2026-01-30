package libSrv

import (
	"crypto/md5"
	"encoding/hex"
	"time"

	jwt5 "github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"

	"golang.org/x/crypto/bcrypt"
)

// @ Armazena os dados relativos ao token JWT
type jwtCustomClaims struct {
	UserName string   `json:"username"`
	Group    []string `json:"group"`
	jwt5.RegisteredClaims
}

// HashMD5 : dd
func HashToMD5(passwordPar string) string {
	var (
		senhaLocal string
	)

	h := md5.New()
	h.Write([]byte(passwordPar))
	senhaLocal = hex.EncodeToString(h.Sum(nil))
	return senhaLocal
}

func HashToBCrypt(passwordPar string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(passwordPar), 10)
	return string(bytes), err
}

// @ Cria um token JWT
func JwtCreateToken(userNamePar string, groupPar string, jwtTempoVidaPar time.Duration, jwtTempoVidaRefreshPar time.Duration, palavraSecretaPar string, palavraSecretaRefreshPar string) (string, string, error) {

	// var groups []string

	// groups[0] = groupPar

	// Set custom claims
	claims := &jwtCustomClaims{
		UserName: userNamePar,
		Group:    []string{groupPar, "grupo1", "grupo2", "grupo3", "grupo4", "grupo5", "grupo6", "grupo7", "grupo8", "grupo9", "grupo10"},
		RegisteredClaims: jwt5.RegisteredClaims{
			ExpiresAt: jwt5.NewNumericDate(time.Now().Add(time.Minute * jwtTempoVidaPar)),
		},
	}

	// Set custom claims
	claimsRefresh := &jwtCustomClaims{
		UserName: userNamePar,
		Group:    []string{groupPar, "grupo1", "grupo2", "grupo3", "grupo4", "grupo5", "grupo6", "grupo7", "grupo8", "grupo9", "grupo10"},
		RegisteredClaims: jwt5.RegisteredClaims{
			ExpiresAt: jwt5.NewNumericDate(time.Now().Add(time.Minute * jwtTempoVidaRefreshPar)),
		},
	}

	// Create token with claims
	token := jwt5.NewWithClaims(jwt5.SigningMethodHS256, claims)
	tokenRefresh := jwt5.NewWithClaims(jwt5.SigningMethodHS256, claimsRefresh)

	// Generate encoded token and send it as response.
	t, err := token.SignedString([]byte(palavraSecretaPar))
	if err != nil {
		return "", "", err
	}

	tRefresh, err := tokenRefresh.SignedString([]byte(palavraSecretaRefreshPar))
	if err != nil {
		return "", "", err
	}

	return t, tRefresh, nil
}

func JwtRenewToken(userPar *jwt5.Token, jwtTempoVidaPar time.Duration, palavraSecretaPar string) (string, error) {
	// user := c.Get("user").(*jwt.Token)
	claimsToken := userPar.Claims.(*jwtCustomClaims)

	claims := &jwtCustomClaims{
		UserName: claimsToken.UserName,
		Group:    claimsToken.Group,
		RegisteredClaims: jwt5.RegisteredClaims{
			ExpiresAt: jwt5.NewNumericDate(time.Now().Add(time.Minute * jwtTempoVidaPar)),
		},
	}

	// Create token with claims
	token := jwt5.NewWithClaims(jwt5.SigningMethodHS256, claims)

	// Generate encoded token and send it as response.
	t, err := token.SignedString([]byte(palavraSecretaPar))

	if err != nil {
		return "", err
	}

	return t, nil
}

func GetUsername(c echo.Context) string {
	//println("[criptografia|GetUsername] valor user:", user.Claims)
	user := c.Get("user").(*jwt5.Token)
	claims := user.Claims.(jwt5.MapClaims)
	name := claims["username"].(string)
	return name
}
