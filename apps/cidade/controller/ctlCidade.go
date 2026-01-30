package controller

import (
	"net/http"
	mdlCidade "srvApp/apps/cidade/model"
	libSrv "srvApp/libSrv"

	"github.com/labstack/echo/v4"
)

func InsertCidade(c echo.Context) error {
	var regRequest mdlCidade.VdaCidadeST

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":      "error",
			"msg":         "[ctlCidade.go|InsertCidade] Erro de bind:" + err.Error(),
			"regReturn":   -1,
			"rowAffected": 0,
		})
	}

	usernameLog := libSrv.GetUsername(c)
	regReturn, rowAffected, err := mdlCidade.InsertCidade(regRequest, usernameLog)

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

func GetAllCidades(c echo.Context) error {
	usernameLog := libSrv.GetUsername(c)
	regReturn, rowAffected, err := mdlCidade.GetAllCidades(usernameLog)

	if err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":      "error",
			"msg":         err.Error(),
			"regReturn":   -1,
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

func GetCidadeByID(c echo.Context) error {

	var regRequest = struct {
		CidadeID int64
	}{}

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":      "error",
			"msg":         "[ctlCidade.go|GetCidadeByID] Erro de bind:" + err.Error(),
			"regReturn":   -1,
			"rowAffected": -1,
		})
	}

	usernameLog := libSrv.GetUsername(c)
	regReturn, rowAffected, err := mdlCidade.GetCidadeByID(regRequest.CidadeID, usernameLog)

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

func UpdateCidade(c echo.Context) error {
	var regRequest mdlCidade.VdaCidadeST

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":      "error",
			"msg":         "[ctlCidade.go|UpdateCidade] Erro de bind:" + err.Error(),
			"regReturn":   nil,
			"rowAffected": -1,
		})
	}

	usernameLog := libSrv.GetUsername(c)
	regReturn, rowAffected, err := mdlCidade.UpdateCidade(regRequest, usernameLog)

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

func DeleteCidade(c echo.Context) error {
	var regRequest = struct {
		CidadeID int64
	}{}

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":      "error",
			"msg":         "[ctlCidade.go|GetCidadesByID] Erro de bind:" + err.Error(),
			"regReturn":   -1,
			"rowAffected": -1,
		})
	}

	usernameLog := libSrv.GetUsername(c)
	regReturn, rowAffected, err := mdlCidade.DeleteCidade(regRequest.CidadeID, usernameLog)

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
