package controller

import (
	"net/http"
	mdlEpidemia "srvApp/apps/epidemia/model"

	"github.com/labstack/echo/v4"
)

func InsertEpidemia(c echo.Context) error {
	var regRequest mdlEpidemia.VdaEpidemiaST

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlEpidemia.go|InsertEpidemia] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	regReturn, err := mdlEpidemia.InsertEpidemia(regRequest)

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

func GetAllEpidemias(c echo.Context) error {

	regReturn, err := mdlEpidemia.GetAllEpidemias()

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

func GetEpidemiaByID(c echo.Context) error {

	var regRequest = struct {
		EpidemiaID int64
	}{}

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlEpidemia.go|GetEpidemiaByID] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	regReturn, err := mdlEpidemia.GetEpidemiaByID(regRequest.EpidemiaID)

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

func UpdateEpidemia(c echo.Context) error {
	var regRequest mdlEpidemia.VdaEpidemiaST

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlEpidemia.go|UpdateEpidemia] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	regReturn, err := mdlEpidemia.UpdateEpidemia(regRequest)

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

func DeleteEpidemia(c echo.Context) error {
	var regRequest = struct {
		EpidemiaID int64
	}{}

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlEpidemia.go|GetEpidemiasByID] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	regReturn, err := mdlEpidemia.DeleteEpidemia(regRequest.EpidemiaID)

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
