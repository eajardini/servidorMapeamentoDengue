package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	database "srvApp/database"
	"strconv"
	"strings"

	"github.com/jmoiron/sqlx"
)

// Copiar os campos da tabela para cá.
type VdaOcorrenciaST struct {
	Ocorrenciaid                int64
	Removido                    bool
	UnidBasicaSaudeIDFK         int64
	NomeSuspeito                string
	Datacadastro                string
	Dataocorrencia              string
	Epidemiaidfk                int64
	Logradouroidfk              int64
	Numero                      int
	Latitude                    float64
	Longitude                   float64
	Bairroidfk                  int64
	Localtrabalho               *string
	LogradourolocaltrabalhoIDFK *int64
	Numerolocaltrabalho         *int
	Latitudelocaltrabalho       *float64
	Longitudelocaltrabalho      *float64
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

// @ Faz chamada à API do Google Maps e recupera a Lat e Long
func GetGeoAddress(addressPar string) (any, error) {

	const apiKey = "colocar aqui a api"

	address := addressPar

	// Encode the address to be used in the URL
	encodedAddress := url.QueryEscape(address)

	// Build the URL for the Geocoding API request
	apiURL := fmt.Sprintf("https://maps.googleapis.com/maps/api/geocode/json?address=%s&key=%s", encodedAddress, apiKey)

	// Make the HTTP request
	response, err := http.Get(apiURL)
	if err != nil {
		return nil, errors.New("[mdlOcorrencia.go|GetGeoAddress] Erro de request em API do Google MAPS:" + err.Error())
	}

	defer response.Body.Close()

	// Read the response body
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, errors.New("[mdlOcorrencia.go|GetGeoAddress] Erro de io.ReadAll no Body:" + err.Error())
	}

	// Parse the JSON response
	var result map[string]interface{}
	err = json.Unmarshal(body, &result)
	if err != nil {
		return nil, errors.New("[mdlOcorrencia.go|GetGeoAddress] Erro de json.Unmarshal no Body:" + err.Error())
	}

	// Check if the request was successful
	status := result["status"].(string)
	if status != "OK" {
		return nil, errors.New("[ctlOcorrencia.go|GetGeoAddress] Erro de status:" + err.Error())
	}

	// Extract latitude and longitude from the response
	geometry := result["results"].([]interface{})[0].(map[string]interface{})["geometry"].(map[string]interface{})
	location := geometry["location"].(map[string]interface{})
	latitude := location["lat"].(float64)
	longitude := location["lng"].(float64)

	addressComponents := result["results"].([]interface{})[0].(map[string]interface{})["address_components"].([]interface{})

	var streetNumber string
	streetNumber = ""
	for _, component := range addressComponents {
		types := component.(map[string]interface{})["types"].([]interface{})
		if contains(types, "street_number") {
			streetNumber = component.(map[string]interface{})["short_name"].(string)
			break
		}
	}

	var regReturn = struct {
		Latitude     float64
		Longitude    float64
		StreetNumber string
	}{
		Latitude:     latitude,
		Longitude:    longitude,
		StreetNumber: strings.TrimSpace(streetNumber),
	}

	return regReturn, nil
}

// @ Monta a string de busca para Latitude e Longitude
func MakeGeoCodeAdress(logradouroIDPar int64, numeroPar int, txPar *sqlx.Tx) (any, error) {

	logradouro := struct {
		NomeLogradouro string
		Nomecidade     string
		Uf             string
	}{}

	txPar.Get(&logradouro, `
	select nomelogradouro, nomecidade, uf
  from vdalogradouro log, vdacidade cid, vdaestado est
	where log.cidadeidfk = cid.cidadeid
		and cid.estadoidfk = est.estadoid
		and logradouroid = $1`, logradouroIDPar)

	enderecoBuscaMap := logradouro.NomeLogradouro + "," + fmt.Sprint(numeroPar) + "," + logradouro.Nomecidade + "," + logradouro.Uf + "," + "brazil"

	//fmt.Println("[ctlOcorrencia.go|GetGeoCode] valor de enderecoBuscaMap:", enderecoBuscaMap)

	geoCodeAny, err := GetGeoAddress(enderecoBuscaMap)
	if err != nil {
		return nil, errors.New("[ctlOcorrencia.go|GetGeoAddress] Erro de status:" + err.Error())
	}

	geoCode := geoCodeAny.(struct {
		Latitude     float64
		Longitude    float64
		StreetNumber string
	})
	println("***[mdOcorrencia.go|MakeGeoCodeAdress] valor de geoCCode.Street: ", geoCode.StreetNumber)
	if geoCode.StreetNumber == "" {
		println("***[mdOcorrencia.go|MakeGeoCodeAdress] valor 27 * ")
		return nil, errors.New("[ctlOcorrencia.go|GetGeoAddress] Não foi encontrado o endereço pelo Google Maps")
	}

	return geoCode, nil
}

func InsertOcorrencia(regPar VdaOcorrenciaST, userNamePar string) (int64, error) {
	tipoNovoRegistro := "Ocorrencia" //@ Substituir aqui pelo tipo do registro
	db := database.GetDBConnection()

	query := `
	insert into 
    vdaocorrencia (
      ocorrenciaid, 
      removido, 
			unidbasicasaudeidfk,
			nomesuspeito,
			datacadastro,
			dataocorrencia,
			epidemiaidfk,
			logradouroidfk,
			numero,
			latitude,
			longitude,
			bairroidfk,
			localtrabalho,
			logradouroLocalTrabalhoidfk,
			numerolocaltrabalho,
			latitudelocaltrabalho,
			longitudelocaltrabalho
    )
  values
    (
      default, 
      false, 			
			:unidbasicasaudeidfk,
			:nomesuspeito,
			:datacadastro,
			:dataocorrencia,
			:epidemiaidfk,
			:logradouroidfk,
			:numero,
			:latitude,
			:longitude,
			:bairroidfk,
			:localtrabalho,
			:logradourolocaltrabalhoidfk,
			:numerolocaltrabalho,
			:latitudelocaltrabalho,
			:longitudelocaltrabalho      
    );
	`

	tx := db.MustBegin()
	{
		// ***** Início: Encontra a Lat e Long do endereço da ocorrência
		geoCode, err := MakeGeoCodeAdress(regPar.Logradouroidfk, regPar.Numero, tx)
		if err != nil {
			tx.Rollback()
			return -1, errors.New("[mdOcorrencia.go|InsertOcorrencia] Ocorreu um erro no momento de buscar o GeoCode do Logradouro:" + err.Error())
		}
		println("***[mdOcorrencia.go|InsertOcorrencia] valor 2* ")
		//@ Resposta feita pelo ChatGtp
		location := geoCode.(struct {
			Latitude     float64
			Longitude    float64
			StreetNumber string
		})

		regPar.Latitude = location.Latitude
		regPar.Longitude = location.Longitude
		println("***[mdOcorrencia.go|InsertOcorrencia] valor de regPar: ", strconv.FormatFloat(regPar.Latitude, 'f', -1, 64), " | ", strconv.FormatFloat(regPar.Longitude, 'f', -1, 64))
	} // ***** Fim: Encontra a Lat e Long do endereço da ocorrência

	{ // ***** Início: Encontra a Lat e Long do endereço do local de trabalho
		if regPar.LogradourolocaltrabalhoIDFK != nil {
			geoCode, err := MakeGeoCodeAdress(*regPar.LogradourolocaltrabalhoIDFK, *regPar.Numerolocaltrabalho, tx)
			if err != nil {
				tx.Rollback()
				return -1, errors.New("[mdOcorrencia.go|InsertOcorrencia] Ocorreu um erro no momento de buscar o GeoCode do Local de Trabalho:" + err.Error())
			}

			//@ Resposta feita pelo ChatGtp
			location := geoCode.(struct {
				Latitude     float64
				Longitude    float64
				StreetNumber string
			})

			regPar.Latitudelocaltrabalho = &location.Latitude
			regPar.Longitudelocaltrabalho = &location.Longitude
			//	println("***[mdOcorrencia.go|InsertOcorrencia] valor de regPar LocalTrabalho: ", strconv.FormatFloat(*regPar.Latitudelocaltrabalho, 'f', -1, 64), " | ", strconv.FormatFloat(*regPar.Longitudelocaltrabalho, 'f', -1, 64))
		}
	} // ***** Fim: Encontra a Lat e Long do endereço do local de trabalho

	dmlResult, err := tx.NamedExec(query, regPar)

	if err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key") {
			return 0, errors.New("*** Registro já cadastrado ***")
		} else {
			return -1, errors.New("[mdOcorrencia.go|InsertOcorrencia] Ocorreu um erro no momento de cadastrar uma " + tipoNovoRegistro + ":" + err.Error())
		}
	}

	logRegistro := database.LogRegistroST{
		Usuario:         userNamePar,
		FuncaoChamadora: "InsertOcorrencia",
		Tabela:          "vdaocorrencia",
		OperacaoSql:     "insert",
		Descricao:       " O usuário " + userNamePar + " cadastrou uma nova " + tipoNovoRegistro + " de epidemia ID:" + strconv.FormatInt(regPar.Epidemiaidfk, 10),
	}

	err = database.SetLogRegister(logRegistro, tx)

	if err != nil {
		tx.Rollback()
		return -1, errors.New("[mdOcorrencia.go|InsertOcorrencia] Ocorreu um erro no momento do registro de um novo log para " + tipoNovoRegistro + ":" + err.Error())
	}

	tx.Commit()
	numAffected, _ := dmlResult.RowsAffected()
	return numAffected, nil
}

func GetAllOcorrencias(userNamePar string) (any, error) {

	db := database.GetDBConnection()

	query := `
	SELECT 	ocorrenciaid,removido,unidbasicasaudeidfk,nomesuspeito,datacadastro,dataocorrencia,epidemiaidfk,
					logradouroidfk,numero,latitude,longitude,bairroidfk,localtrabalho,
					logradouroLocalTrabalhoidfk,numerolocaltrabalho,latitudelocaltrabalho,longitudelocaltrabalho
	FROM vdaocorrencia
	where removido = false
	`
	var regReturn []VdaOcorrenciaST

	tx := db.MustBegin()

	err := tx.Select(&regReturn, query)

	if err != nil {
		return nil, errors.New("[mdlOcorrencia.go|GetAllOcorrencias] Ocorreu um erro " + err.Error())
	}

	tx.Commit()
	return regReturn, err

}

func GetOcorrenciaByID(idPar int64, userNamePar string) (any, error) {

	db := database.GetDBConnection()

	query := `
	SELECT 	ocorrenciaid,removido,unidbasicasaudeidfk,nomesuspeito,datacadastro,dataocorrencia,epidemiaidfk,
					logradouroidfk,numero,latitude,longitude,bairroidfk,localtrabalho,
					logradourolocaltrabalhoIDFK,numerolocaltrabalho,latitudelocaltrabalho,longitudelocaltrabalho
	FROM vdaocorrencia
	where removido = false
		and ocorrenciaid = $1
	`
	var regReturn VdaOcorrenciaST

	tx := db.MustBegin()
	err := tx.Get(&regReturn, query, idPar)
	if err != nil {
		if regReturn.Ocorrenciaid == 0 {
			return 0, errors.New("[mdlOcorrencia.go|GetOcorrenciaByID] Registro não localizado")
		}
		return -1, errors.New("[mdlOcorrencia.go|GetOcorrenciaByID] Ocorreu um erro " + err.Error())
	}

	tx.Commit()

	return regReturn, err
}

func UpdateOcorrencia(regPar VdaOcorrenciaST, userNamePar string) (int64, error) {
	tipoNovoRegistro := "Ocorrência" //@ Substituir aqui pelo tipo do registro
	db := database.GetDBConnection()

	query := `
	update 
	vdaocorrencia 
	set 
	removido = false,
	datacadastro = :datacadastro,
	dataocorrencia = :dataocorrencia,
	epidemiaidfk = :epidemiaidfk,
	logradouroidfk = :logradouroidfk,
	numero = :numero,
	bairroidfk = :bairroidfk,
	latitude = :latitude,
	longitude = :longitude
where removido = false
and	ocorrenciaid = :ocorrenciaid;
	`

	tx := db.MustBegin()
	//fmt.Println("***[mdlOcorrencia.go|UpdateOcorrencia] valor de regPar: ", regPar)
	dmlResult, err := tx.NamedExec(query, regPar)

	if err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key") {
			return 0, errors.New("*** Registro já cadastrado ***")
		} else {
			return -1, errors.New("[mdOcorrencia.go|UpdateOcorrencia] Ocorreu um erro no momento de atualizar o Ocorrencia:" + err.Error())
		}
	}

	//*** Log de atividade: início ***/
	logRegistro := database.LogRegistroST{
		Usuario:         userNamePar,
		FuncaoChamadora: "UpdateOcorrencia",
		Tabela:          "vdaocorrencia",
		OperacaoSql:     "update",
		Descricao:       "O usuário " + userNamePar + " atualizou os dados de " + tipoNovoRegistro + " ID:" + strconv.FormatInt(regPar.Ocorrenciaid, 10),
	}

	err = database.SetLogRegister(logRegistro, tx)

	if err != nil {
		tx.Rollback()
		return -1, errors.New("[mdOcorrencia.go|UpdateOcorrencia] Ocorreu um erro no momento do registro de um novo log para " + tipoNovoRegistro + ":" + err.Error())
	}
	//*** Log de atividade: fim ***/

	tx.Commit()

	numAffected, _ := dmlResult.RowsAffected()
	if numAffected == 0 {
		return 0, errors.New("*** Registro não localizado ***")
	}

	return numAffected, nil
}

func DeleteOcorrencia(idPar int64, userNamePar string) (any, error) {
	tipoNovoRegistro := "Ocorrencia" //@ Substituir aqui pelo tipo do registro
	db := database.GetDBConnection()

	query := `
	update 
	vdaocorrencia 
set 
	removido = true	
where removido = false
	and	ocorrenciaid = $1;
	`
	tx := db.MustBegin()

	dmlResult, err := tx.Exec(query, idPar)

	if err != nil {
		tx.Rollback()
		return -1, errors.New("[mdOcorrencia.go|DeleteOcorrencia] Ocorreu um erro no momento de remover o registro:" + err.Error())

	}

	//*** Log de atividade: início ***/
	logRegistro := database.LogRegistroST{
		Usuario:         userNamePar,
		FuncaoChamadora: "DeleteOcorrencia",
		Tabela:          "vdaocorrencia",
		OperacaoSql:     "update",
		Descricao:       "O usuário " + userNamePar + " deletou (soft delete) os dados de " + tipoNovoRegistro + " ID:" + strconv.FormatInt(idPar, 10),
	}

	err = database.SetLogRegister(logRegistro, tx)

	if err != nil {
		tx.Rollback()
		return -1, errors.New("[mdOcorrencia.go|DeleteOcorrencia] Ocorreu um erro no momento do registro de um novo log para " + tipoNovoRegistro + ":" + err.Error())
	}
	//*** Log de atividade: fim ***/

	tx.Commit()

	numAffected, _ := dmlResult.RowsAffected()
	if numAffected == 0 {
		return 0, errors.New("*** Registro não localizado ***")
	}
	return numAffected, nil
}
