package controller

import (
	"net/http"
	mdlEstado "srvApp/apps/estado/model"
	libSrv "srvApp/libSrv"

	"github.com/labstack/echo/v4"
)

func InsertEstado(c echo.Context) error {
	var regRequest mdlEstado.VdaEstadoST

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":      "error",
			"msg":         "[ctlEstado.go|InsertEstado] Erro de bind:" + err.Error(),
			"regReturn":   -1,
			"rowAffected": 0,
		})
	}

	usernameLog := libSrv.GetUsername(c)
	regReturn, rowAffected, err := mdlEstado.InsertEstado(regRequest, usernameLog)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":      "error",
			"msg":         err.Error(),
			"regReturn":   regReturn,
			"rowAffected": rowAffected,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":      "success",
		"msg":         "ok",
		"regReturn":   regReturn,
		"rowAffected": rowAffected,
	})
}

func GetAllEstados(c echo.Context) error {

	usernameLog := libSrv.GetUsername(c)
	regReturn, rowAffected, err := mdlEstado.GetAllEstados(usernameLog)

	if err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":      "error",
			"msg":         err.Error(),
			"regReturn":   nil,
			"rowAffected": -1,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":      "success",
		"msg":         "ok",
		"regReturn":   regReturn,
		"rowAffected": rowAffected,
	})
}

func GetEstadoByID(c echo.Context) error {

	var regRequest = struct {
		EstadoID int64
	}{}

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":      "error",
			"msg":         "[ctlEstado.go|GetEstadoByID] Erro de bind:" + err.Error(),
			"regReturn":   nil,
			"rowAffected": -1,
		})
	}

	usernameLog := libSrv.GetUsername(c)
	regReturn, rowAffected, err := mdlEstado.GetEstadoByID(regRequest.EstadoID, usernameLog)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":      "error",
			"msg":         err.Error(),
			"regReturn":   regReturn,
			"rowAffected": rowAffected,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":      "success",
		"msg":         "ok",
		"regReturn":   regReturn,
		"rowAffected": rowAffected,
	})
}

func UpdateEstado(c echo.Context) error {
	var regRequest mdlEstado.VdaEstadoST

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":      "error",
			"msg":         "[ctlEstado.go|UpdateEstado] Erro de bind:" + err.Error(),
			"regReturn":   nil,
			"rowAffected": -1,
		})
	}

	usernameLog := libSrv.GetUsername(c)
	regReturn, rowAffected, err := mdlEstado.UpdateEstado(regRequest, usernameLog)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":      "error",
			"msg":         err.Error(),
			"regReturn":   regReturn,
			"rowAffected": rowAffected,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":      "success",
		"msg":         "ok",
		"regReturn":   regReturn,
		"rowAffected": rowAffected,
	})
}

func DeleteEstado(c echo.Context) error {
	var regRequest = struct {
		EstadoID int64
	}{}

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":      "error",
			"msg":         "[ctlEstado.go|GetEstadosByID] Erro de bind:" + err.Error(),
			"regReturn":   nil,
			"rowAffected": -1,
		})
	}

	usernameLog := libSrv.GetUsername(c)
	regReturn, rowAffected, err := mdlEstado.DeleteEstado(regRequest.EstadoID, usernameLog)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":      "error",
			"msg":         err.Error(),
			"regReturn":   regReturn,
			"rowAffected": rowAffected,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":      "success",
		"msg":         "ok",
		"regReturn":   regReturn,
		"rowAffected": rowAffected,
	})
}
