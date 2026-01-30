package controller

import (
	"net/http"
	mdlGroup "srvApp/apps/group/model"

	"github.com/labstack/echo/v4"
)

func GetAllGroups(c echo.Context) error {

	regReturn, err := mdlGroup.GetAllGroups()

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

func GetGroupByID(c echo.Context) error {

	type stRegRequest struct {
		Groupid int64
	}

	var regRequest stRegRequest
	if err := c.Bind(&regRequest); err != nil {
		return c.String(http.StatusBadRequest, "[ctlGroup.go|GetGroupByID] Erro de bind:"+err.Error())
	}

	// fmt.Println("***[ctlGroup.go|GetGroupByID] valor de regreturn", regRequest.Groupid)
	regReturn, err := mdlGroup.GetGroupByID(regRequest.Groupid)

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

func InsertGroup(c echo.Context) error {

	var regRequest mdlGroup.AclGroupST

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlGroup.go|InsertGroup] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	//@ Regras de negócio
	//fmt.Println("***[ctlGroup.go|insertGroup] valor de regreturn", regRequest)
	regReturn, err := mdlGroup.InsertGroup(regRequest)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":    "error",
			"msg":       err.Error(),
			"regReturn": regReturn,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":    "success",
		"msg":       "Registro inserido com sucesso",
		"regReturn": regReturn,
	})
}

func UpdateGroup(c echo.Context) error {

	// type stRegRequest struct {
	// 	Groupid int64
	// }

	var regRequest mdlGroup.AclGroupST

	if err := c.Bind(&regRequest); err != nil {
		// return c.String(http.StatusBadRequest, "[ctlGroup.go|InsertGroup] Erro de bind:"+err.Error())
		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlGroup.go|UpdateGroup] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	//@ Regras de negócio
	//fmt.Println("***[ctlGroup.go|insertGroup] valor de regreturn", regRequest)
	regReturn, err := mdlGroup.UpdateGroup(regRequest)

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

func DeleteGroup(c echo.Context) error {

	type stRegRequest struct {
		Groupid int64
	}

	var regRequest stRegRequest

	if err := c.Bind(&regRequest); err != nil {
		// return c.String(http.StatusBadRequest, "[ctlGroup.go|InsertGroup] Erro de bind:"+err.Error())
		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlGroup.go|DeleteGroup] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	//fmt.Println("***[ctlGroup.go|insertGroup] valor de regreturn", regRequest)
	regReturn, err := mdlGroup.DeleteGroup(regRequest.Groupid)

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
