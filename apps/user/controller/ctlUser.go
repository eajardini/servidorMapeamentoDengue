package controller

import (
	"net/http"
	mdlGroup "srvApp/apps/group/model"
	mdlUser "srvApp/apps/user/model"

	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

func GetAllUsers(c echo.Context) error {

	regReturn, err := mdlUser.GetAllUsers()

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"msg": "error",
			"err": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"msg":       "ok",
		"regReturn": regReturn,
	})
}

func GetUserByID(c echo.Context) error {

	type stRegRequest struct {
		Userid int64
	}

	var regRequest stRegRequest
	if err := c.Bind(&regRequest); err != nil {
		return c.String(http.StatusBadRequest, "[ctlUser.go|GetUserByID] Erro de bind:"+err.Error())
	}

	// fmt.Println("***[ctlUser.go|GetUserByID] valor de regreturn", regRequest.Userid)
	regReturn, err := mdlUser.GetUserByID(regRequest.Userid)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"msg": "error",
			"err": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":    "success",
		"msg":       "ok",
		"regReturn": regReturn,
	})
}

func InsertUser(c echo.Context) error {

	var regRequest mdlUser.AclUsersST

	if err := c.Bind(&regRequest); err != nil {
		// return c.String(http.StatusBadRequest, "[ctlUser.go|InsertUser] Erro de bind:"+err.Error())
		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlUser.go|InsertUser] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	//@ Regras de negócio
	passwordHash, _ := bcrypt.GenerateFromPassword([]byte(regRequest.Password), bcrypt.DefaultCost)
	regRequest.Password = string(passwordHash)
	//fmt.Println("***[ctlUser.go|insertUser] valor de regreturn", regRequest)
	regReturn, err := mdlUser.InsertUser(regRequest)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":    "error",
			"msg":       err.Error(),
			"regReturn": regReturn,
		})
	}

	//@ Criando grupo para o usuário recem inserido
	grupoDoUsuario := mdlGroup.AclGroupST{
		Removido:    false,
		Codigogroup: regRequest.Username,
		Tipogroup:   "u",
		Nomegroup:   regRequest.Username,
	}

	_, err = mdlGroup.InsertGroup(grupoDoUsuario)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":    "error",
			"msg":       "[ctlUser.go|InsertUser] Erro ao criar grupo do usuário" + err.Error(),
			"regReturn": regReturn,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":    "success",
		"msg":       "Registro inserido com sucesso",
		"regReturn": regReturn,
	})
}

func UpdateUser(c echo.Context) error {

	// type stRegRequest struct {
	// 	Userid int64
	// }

	var regRequest mdlUser.AclUsersST

	if err := c.Bind(&regRequest); err != nil {
		// return c.String(http.StatusBadRequest, "[ctlUser.go|InsertUser] Erro de bind:"+err.Error())
		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlUser.go|UpdatetUser] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	//@ Regras de negócio
	passwordHash, _ := bcrypt.GenerateFromPassword([]byte(regRequest.Password), bcrypt.DefaultCost)
	regRequest.Password = string(passwordHash)
	//fmt.Println("***[ctlUser.go|insertUser] valor de regreturn", regRequest)
	regReturn, err := mdlUser.UpdateUser(regRequest)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":    "error",
			"msg":       err.Error(),
			"regReturn": regReturn,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":    "success",
		"msg":       "Registro atualizado com sucesso",
		"regReturn": regReturn,
	})
}

func DeleteUser(c echo.Context) error {

	type stRegRequest struct {
		Userid int64
	}

	var regRequest stRegRequest

	if err := c.Bind(&regRequest); err != nil {
		// return c.String(http.StatusBadRequest, "[ctlUser.go|InsertUser] Erro de bind:"+err.Error())
		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlUser.go|DeleteUser] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	//fmt.Println("***[ctlUser.go|insertUser] valor de regreturn", regRequest)
	regReturn, err := mdlUser.DeleteUser(regRequest.Userid)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":    "error",
			"msg":       err.Error(),
			"regReturn": regReturn,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":    "success",
		"msg":       "Registro apagado com sucesso",
		"regReturn": regReturn,
	})
}

func ChangeUserPassword(c echo.Context) error {

	type stRegRequest struct {
		Userid   int64
		Password string
	}

	var regRequest stRegRequest

	if err := c.Bind(&regRequest); err != nil {
		// return c.String(http.StatusBadRequest, "[ctlUser.go|InsertUser] Erro de bind:"+err.Error())
		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlUser.go|ChangeUserPassword] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	//fmt.Println("***[ctlUser.go|insertUser] valor de regreturn", regRequest)
	passwordHash, _ := bcrypt.GenerateFromPassword([]byte(regRequest.Password), bcrypt.DefaultCost)
	regRequest.Password = string(passwordHash)

	regReturn, err := mdlUser.ChangeUserPassword(regRequest.Userid, regRequest.Password)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":    "error",
			"msg":       err.Error(),
			"regReturn": regReturn,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":    "success",
		"msg":       "Password alterado com sucesso",
		"regReturn": regReturn,
	})
}

func InsertUserInGroup(c echo.Context) error {

	type stRegRequest struct {
		Username string
		Userid   int64
		Groupsid []int64
	}

	var regRequest stRegRequest

	if err := c.Bind(&regRequest); err != nil {
		// return c.String(http.StatusBadRequest, "[ctlUser.go|InsertUser] Erro de bind:"+err.Error())
		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlUser.go|InsertUserInGroup] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	err := mdlUser.InsertUserInGroup(regRequest.Username, regRequest.Userid, regRequest.Groupsid)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":    "error",
			"msg":       err.Error(),
			"regReturn": -1,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":    "success",
		"msg":       "Grupos atribuídos ao usuário com sucesso",
		"regReturn": 0,
	})
}
