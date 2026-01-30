package controller

import (
	"net/http"
	mdlBairro "srvApp/apps/bairro/model"

	"github.com/labstack/echo/v4"
)

func GetAllBairros(c echo.Context) error {

	regReturn, err := mdlBairro.GetAllBairros()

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

func GetBairrosByID(c echo.Context) error {

	var regRequest = struct {
		BairroID int64
	}{}

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlBairro.go|GetBairrosByID] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	regReturn, err := mdlBairro.GetBairrosByID(regRequest.BairroID)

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

func InsertBairro(c echo.Context) error {
	var regRequest mdlBairro.VdaBairroST

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlBairro.go|InsertBairro] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	regReturn, err := mdlBairro.InsertBairro(regRequest)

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

func UpdateBairro(c echo.Context) error {
	var regRequest mdlBairro.VdaBairroST

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlBairro.go|UpdateBairro] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	regReturn, err := mdlBairro.UpdateBairro(regRequest)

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

func DeleteBairro(c echo.Context) error {
	var regRequest = struct {
		BairroID int64
	}{}

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlBairro.go|GetBairrosByID] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	regReturn, err := mdlBairro.DeleteBairro(regRequest.BairroID)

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
