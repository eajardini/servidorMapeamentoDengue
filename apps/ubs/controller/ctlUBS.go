package controller

import (
	"net/http"
	mdlUBS "srvApp/apps/ubs/model"
	libSrv "srvApp/libSrv"

	"github.com/labstack/echo/v4"
)

func InsertUBS(c echo.Context) error {
	var regRequest mdlUBS.UnidBasicaSaudeST

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":      "error",
			"msg":         "[ctlUBS.go|InsertUBS] Erro de bind:" + err.Error(),
			"regReturn":   -1,
			"rowAffected": 0,
		})
	}

	usernameLog := libSrv.GetUsername(c)
	regReturn, rowAffected, err := mdlUBS.InsertUBS(regRequest, usernameLog)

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

func GetAllUBSs(c echo.Context) error {
	usernameLog := libSrv.GetUsername(c)
	regReturn, rowAffected, err := mdlUBS.GetAllUBSs(usernameLog)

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

func GetUBSByID(c echo.Context) error {

	var regRequest = struct {
		UnidBasicaSaudeID int64
	}{}

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":      "error",
			"msg":         "[ctlUBS.go|GetUBSByID] Erro de bind:" + err.Error(),
			"regReturn":   -1,
			"rowAffected": -1,
		})
	}

	usernameLog := libSrv.GetUsername(c)
	regReturn, rowAffected, err := mdlUBS.GetUBSByID(regRequest.UnidBasicaSaudeID, usernameLog)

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

func UpdateUBS(c echo.Context) error {
	var regRequest mdlUBS.UnidBasicaSaudeST

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":      "error",
			"msg":         "[ctlUBS.go|UpdateUBS] Erro de bind:" + err.Error(),
			"regReturn":   nil,
			"rowAffected": -1,
		})
	}

	usernameLog := libSrv.GetUsername(c)
	regReturn, rowAffected, err := mdlUBS.UpdateUBS(regRequest, usernameLog)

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

func DeleteUBS(c echo.Context) error {
	var regRequest = struct {
		UnidBasicaSaudeID int64
	}{}

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":      "error",
			"msg":         "[ctlUBS.go|GetUBSsByID] Erro de bind:" + err.Error(),
			"regReturn":   -1,
			"rowAffected": -1,
		})
	}

	usernameLog := libSrv.GetUsername(c)
	regReturn, rowAffected, err := mdlUBS.DeleteUBS(regRequest.UnidBasicaSaudeID, usernameLog)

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
