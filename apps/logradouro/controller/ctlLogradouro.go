package controller

import (
	"net/http"
	mdlLogradouro "srvApp/apps/logradouro/model"
	libSrv "srvApp/libSrv"

	"github.com/labstack/echo/v4"
)

func InsertLogradouro(c echo.Context) error {
	var regRequest mdlLogradouro.VdaLogradouroST

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlLogradouro.go|InsertLogradouro] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	usernameLog := libSrv.GetUsername(c)
	// fmt.Println("[ctlLogradouro.go|InsertLogradouro] valor username:", username)

	regReturn, err := mdlLogradouro.InsertLogradouro(regRequest, usernameLog)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":    "error",
			"msg":       err.Error(),
			"regReturn": -1,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":    "success",
		"msg":       "ok",
		"regReturn": regReturn,
	})
}

func GetAllLogradouros(c echo.Context) error {

	usernameLog := libSrv.GetUsername(c)
	regReturn, err := mdlLogradouro.GetAllLogradouros(usernameLog)

	if err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       err.Error(),
			"regReturn": -1,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":    "success",
		"msg":       "ok",
		"regReturn": regReturn,
	})
}

func GetLogradouroByID(c echo.Context) error {

	var regRequest = struct {
		LogradouroID int64
	}{}

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlLogradouro.go|GetLogradouroByID] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	usernameLog := libSrv.GetUsername(c)
	regReturn, err := mdlLogradouro.GetLogradouroByID(regRequest.LogradouroID, usernameLog)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":    "error",
			"msg":       err.Error(),
			"regReturn": -1,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":    "success",
		"msg":       "ok",
		"regReturn": regReturn,
	})
}

func UpdateLogradouro(c echo.Context) error {
	var regRequest mdlLogradouro.VdaLogradouroST

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlLogradouro.go|UpdateLogradouro] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	usernameLog := libSrv.GetUsername(c)
	regReturn, err := mdlLogradouro.UpdateLogradouro(regRequest, usernameLog)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":    "error",
			"msg":       err.Error(),
			"regReturn": -1,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":    "success",
		"msg":       "ok",
		"regReturn": regReturn,
	})
}

func DeleteLogradouro(c echo.Context) error {
	var regRequest = struct {
		LogradouroID int64
	}{}

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlLogradouro.go|GetLogradourosByID] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	usernameLog := libSrv.GetUsername(c)
	regReturn, err := mdlLogradouro.DeleteLogradouro(regRequest.LogradouroID, usernameLog)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":    "error",
			"msg":       err.Error(),
			"regReturn": -1,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":    "success",
		"msg":       "ok",
		"regReturn": regReturn,
	})
}
