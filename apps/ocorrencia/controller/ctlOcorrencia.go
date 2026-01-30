package controller

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	mdlOcorrencia "srvApp/apps/ocorrencia/model"
	libSrv "srvApp/libSrv"

	"github.com/labstack/echo/v4"
)

func InsertOcorrencia(c echo.Context) error {
	var regRequest mdlOcorrencia.VdaOcorrenciaST

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":      "error",
			"msg":         "[ctlOcorrencia.go|InsertOcorrencia] Erro de bind:" + err.Error(),
			"regReturn":   -1,
			"rowAffected": 0,
		})
	}

	// fmt.Println("***[ctlOcorrencia.go|InsertOcorrencia] valor de regRequest: ", regRequest)
	usernameLog := libSrv.GetUsername(c)
	regReturn, err := mdlOcorrencia.InsertOcorrencia(regRequest, usernameLog)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":    "error",
			"msg":       err.Error(),
			"regReturn": regReturn,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":    "success",
		"msg":       "ok",
		"regReturn": regReturn,
	})
}

func GetAllOcorrencias(c echo.Context) error {

	usernameLog := libSrv.GetUsername(c)
	regReturn, err := mdlOcorrencia.GetAllOcorrencias(usernameLog)

	if err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       err.Error(),
			"regReturn": regReturn,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":    "success",
		"msg":       "ok",
		"regReturn": regReturn,
	})
}

func GetOcorrenciaByID(c echo.Context) error {

	var regRequest = struct {
		OcorrenciaID int64
	}{}

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlOcorrencia.go|GetOcorrenciaByID] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}
	usernameLog := libSrv.GetUsername(c)
	regReturn, err := mdlOcorrencia.GetOcorrenciaByID(regRequest.OcorrenciaID, usernameLog)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":    "error",
			"msg":       err.Error(),
			"regReturn": regReturn,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":    "success",
		"msg":       "ok",
		"regReturn": regReturn,
	})
}

func UpdateOcorrencia(c echo.Context) error {
	var regRequest mdlOcorrencia.VdaOcorrenciaST

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlOcorrencia.go|UpdateOcorrencia] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	usernameLog := libSrv.GetUsername(c)
	regReturn, err := mdlOcorrencia.UpdateOcorrencia(regRequest, usernameLog)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":    "error",
			"msg":       err.Error(),
			"regReturn": regReturn,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":    "success",
		"msg":       "ok",
		"regReturn": regReturn,
	})
}

func DeleteOcorrencia(c echo.Context) error {
	var regRequest = struct {
		OcorrenciaID int64
	}{}

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlOcorrencia.go|GetOcorrenciasByID] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}
	usernameLog := libSrv.GetUsername(c)
	regReturn, err := mdlOcorrencia.DeleteOcorrencia(regRequest.OcorrenciaID, usernameLog)

	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":    "error",
			"msg":       err.Error(),
			"regReturn": regReturn,
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":    "success",
		"msg":       "ok",
		"regReturn": regReturn,
	})
}

// Usada pela função que busca Lat e Long
// Helper function to check if a slice contains a given element
func contains(slice []interface{}, element interface{}) bool {
	for _, item := range slice {
		if item == element {
			return true
		}
	}
	return false
}

// @ Busca Lat e Long como uma API.
// @ Não estou usando esta função. Vou utilizar internamente a GetGeoCode
func GetGeoAddress(c echo.Context) error {

	const apiKey = "Colocar Aqui a API"

	var regRequest = struct {
		Endereco string
	}{}

	if err := c.Bind(&regRequest); err != nil {

		return c.JSON(http.StatusBadRequest, echo.Map{
			"status":    "error",
			"msg":       "[ctlOcorrencia|GetGeoAddress] Erro de bind:" + err.Error(),
			"regReturn": -1,
		})
	}

	//address := "rua antonio pinheiro junior 200, fernandopolis, SP, Brasil"
	address := regRequest.Endereco

	// Encode the address to be used in the URL
	encodedAddress := url.QueryEscape(address)

	// Build the URL for the Geocoding API request
	apiURL := fmt.Sprintf("https://maps.googleapis.com/maps/api/geocode/json?address=%s&key=%s", encodedAddress, apiKey)

	//@ Make the HTTP request
	response, err := http.Get(apiURL)
	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":    "error",
			"msg":       "[ctlOcorrencia.go|GetGeoAddress] Erro de request em API do Google MAPS:" + err.Error(),
			"regReturn": -1,
		})
	}

	defer response.Body.Close()

	// Read the response body
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":    "error",
			"msg":       "[ctlOcorrencia.go|GetGeoAddress] Erro de io.ReadAll no Body:" + err.Error(),
			"regReturn": -1,
		})
	}

	// Parse the JSON response
	var result map[string]interface{}
	err = json.Unmarshal(body, &result)
	if err != nil {
		return c.JSON(http.StatusOK, echo.Map{
			"status":    "error",
			"msg":       "[ctlOcorrencia.go|GetGeoAddress] Erro de json.Unmarshal no Body:" + err.Error(),
			"regReturn": -1,
		})
	}

	// Check if the request was successful

	// Erro foi nas linhas logo abaixo
	status := result["status"].(string)
	//fmt.Println("Status:" + result["status"].(string))
	if status != "OK" {
		return c.JSON(http.StatusOK, echo.Map{
			"status":    "error",
			"msg":       "[ctlOcorrencia.go|GetGeoAddress] Erro de status:" + err.Error(),
			"regReturn": -1,
		})
	}

	// Extract latitude and longitude from the response
	//fmt.Println("[ctlOcorrencia|GetGeoAddress] Valor result:", result["results"])
	geometry := result["results"].([]interface{})[0].(map[string]interface{})["geometry"].(map[string]interface{})
	location := geometry["location"].(map[string]interface{})
	latitude := location["lat"].(float64)
	longitude := location["lng"].(float64)
	fmt.Printf("Latitude: %f, Longitude: %f\n", latitude, longitude)

	addressComponents := result["results"].([]interface{})[0].(map[string]interface{})["address_components"].([]interface{})

	var streetNumber string
	for _, component := range addressComponents {
		types := component.(map[string]interface{})["types"].([]interface{})
		if contains(types, "street_number") {
			streetNumber = component.(map[string]interface{})["short_name"].(string)
			break
		}
	}

	//fmt.Printf("Latitude: %f, Longitude: %f, Street Number: %s\n", latitude, longitude, streetNumber)
	var regReturn = struct {
		Latitude     float64
		Longitude    float64
		StreetNumber string
	}{
		Latitude:     latitude,
		Longitude:    longitude,
		StreetNumber: streetNumber,
	}

	return c.JSON(http.StatusOK, echo.Map{
		"status":    "success",
		"msg":       "ok",
		"regReturn": regReturn,
	})
}
