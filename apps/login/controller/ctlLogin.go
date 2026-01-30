package controller

import (
	"net/http"
	"reflect"
	"time"

	mdlLogin "srvApp/apps/login/model"
	"srvApp/config"
	"srvApp/libSrv"

	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

func Login(c echo.Context) error {
	type stRegRequest struct {
		Username string
		Password string
	}
	var regRequest stRegRequest

	// u := new(User)
	if err := c.Bind(&regRequest); err != nil {
		return c.String(http.StatusBadRequest, "[ctlLogin.go|Login] Erro de bind:"+err.Error())
	}

	// fmt.Println("[ctlLogin.go|Login] Valor do Bind", regRequest)

	regReturn, err := mdlLogin.Login(regRequest.Username)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"err": err.Error(),
		})
	}

	val := reflect.ValueOf(regReturn)

	//@ Compara a senha do usuário
	err = bcrypt.CompareHashAndPassword([]byte(val.Index(0).FieldByName("Password").String()), []byte(regRequest.Password))

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"err": "[cltLogin|Login] Usuário ou senha incorreto!",
		})
	}

	//@ Gera o Token
	PrincipalConfig, _ := config.InitConfigFile()
	token, tokenRefresh, err := libSrv.JwtCreateToken(val.Index(0).FieldByName("Username").String(), "sem grupo", time.Duration(PrincipalConfig.JwtTempoVida), time.Duration(PrincipalConfig.JwtRefreshTempoVida), PrincipalConfig.Jwtchave, PrincipalConfig.JwtchaveRefresh)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"err": err.Error(),
		})
	}
	//fmt.Println("[ctlLogin.go|Login] Valor token:", token)

	return c.JSON(http.StatusOK, echo.Map{
		"auth":                    true,
		"username":                val.Index(0).FieldByName("Username").String(),
		"token":                   token,
		"tokenRefresh":            tokenRefresh,
		"tempoInativoMaximoFront": PrincipalConfig.TempoInativoMaximoFront,
	})
}

func JwtRefreshToken(c echo.Context) error {

	type stRegRequest struct {
		Username string
	}

	var regRequest stRegRequest

	// u := new(User)
	if err := c.Bind(&regRequest); err != nil {
		return c.String(http.StatusBadRequest, "[ctlLogin.go|JwtRefreshToken] Erro de bind:"+err.Error())
	}

	// @ Gera o Token
	PrincipalConfig, _ := config.InitConfigFile()
	token, _, err := libSrv.JwtCreateToken(regRequest.Username, "sem grupo", time.Duration(PrincipalConfig.JwtTempoVida), time.Duration(PrincipalConfig.JwtRefreshTempoVida), PrincipalConfig.Jwtchave, PrincipalConfig.JwtchaveRefresh)

	if err != nil {
		return err
	}
	//fmt.Println("[ctlLogin.go|Login] Valor token:", token)

	return c.JSON(http.StatusOK, echo.Map{
		"token": token,
	})

}
