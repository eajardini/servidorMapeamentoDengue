package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"testing"

	mdlOcorrencia "srvApp/apps/ocorrencia/model"

	"github.com/brianvoe/gofakeit/v6"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
)

// @ Faz conexão com banco de dados
func MakeDBConnection() *sqlx.DB {
	bancoDeDadosConfig := struct {
		SGBD     string
		Host     string
		User     string
		Port     string
		Ssl      string
		Timezone string
		Database string
		Password string
	}{
		SGBD:     "postgres",
		Host:     "172.17.0.1",
		User:     "vdadmin",
		Port:     "5432",
		Ssl:      "disable",
		Timezone: "America/Sao_Paulo",
		Database: "vdadosdev",
		Password: "p0stdb@!",
	}

	stringConexaoLocal := fmt.Sprintf("user=%s password=%s dbname=%s host=%s sslmode=%s timezone=%s",
		bancoDeDadosConfig.User, bancoDeDadosConfig.Password, bancoDeDadosConfig.Database,
		bancoDeDadosConfig.Host, bancoDeDadosConfig.Ssl, bancoDeDadosConfig.Timezone)

	db, err := sqlx.Connect("postgres", stringConexaoLocal)

	if err != nil {
		log.Fatalln(err)
		fmt.Printf("[ocorrencia_test.go| MakeDBConnection] Não foi possível fazer conexão ao banco de dados: %s", err)
	}

	return db
}

// @ Faz login para pegar o token
func MakeLogin() string {
	var jwtToken string
	credencial := []byte(`
	{
		"username": "qwe",    
		"passWord": "76d80224611fc919a5d54f0ff9fba446"
	}
	`)
	req, _ := http.NewRequest("POST", "http://localhost:20100/login", bytes.NewReader(credencial))
	req.Header.Set("content-type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		println("[ocorrencia_test.go|MakeLogin] Erro ao tentar fazer login:" + err.Error())
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	bodyJSON := map[string]any{}
	if err = json.Unmarshal(body, &bodyJSON); err != nil {
		println("[ocorrencia_test.go|MakeLogin] Erro ao tentar mapear JSONN:" + err.Error())
	}

	jwtToken = bodyJSON["token"].(string)
	return jwtToken
}

// @ faz requisição nas APIs de teste
func MakeRequest(metodoPar string, urlPar string, jsonDataPar []byte) (map[string]any, error) {
	jwtToken := MakeLogin() //@ faz login para pegar o token

	req, _ := http.NewRequest(metodoPar, urlPar, bytes.NewReader(jsonDataPar))
	req.Header.Set("content-type", "application/json")
	req.Header.Set("Authorization", "Bearer "+jwtToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		println("[ocorrencia_test.go|MakeRequest] Erro ao fazer request para a url: " + urlPar + " - " + err.Error())
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		println("[ocorrencia_test.go|MakeRequest] Erro ao fazer io.ReadAll:" + err.Error())
	}

	bodyJSON := map[string]any{}
	if err = json.Unmarshal(body, &bodyJSON); err != nil {
		println("[ocorrencia_test.go|MakeRequest] Erro ao fazer json.Unmarshal:" + err.Error())
	}

	return bodyJSON, nil
}

// @ Teste de inserção de Ocorrencia
func Test_InsertOcorrencia(t *testing.T) {
	db := MakeDBConnection()

	var epidemiaid int64
	db.Get(&epidemiaid, "select max(epidemiaid) from vdaepidemia")

	var logradouroid int64
	db.Get(&logradouroid, "select max(logradouroid) from vdalogradouro")

	var bairroid int64
	db.Get(&bairroid, "select max(bairroid) from vdabairro")

	data := mdlOcorrencia.VdaOcorrenciaST{
		Datacadastro:   gofakeit.Date().Format("2006-01-02"),
		Dataocorrencia: gofakeit.Date().Format("2006-01-02 15:04:05"),
		Epidemiaidfk:   epidemiaid,
		Logradouroidfk: logradouroid,
		Numero:         int(gofakeit.Uint8()),
		Bairroidfk:     bairroid,
		Latitude:       gofakeit.Float64Range(-1, 60),
		Longitude:      gofakeit.Float64Range(-1, 60),
	}
	jsonData, err := json.Marshal(data)

	bodyJSON, err := MakeRequest("POST", "http://localhost:20100/acl/ocorrencia/v1/InsertOcorrencia", jsonData)
	if err != nil {
		println("[ocorrencia_test.go|Test_InsertOcorrencia] Erro ao tentar fazer request:" + err.Error())
	}

	msg := bodyJSON["msg"]
	assert.Equal(t, msg, "ok")

	regReturn := bodyJSON["regReturn"]
	assert.Equal(t, regReturn, float64(1))
}

func Test_GetAllOcorrencias(t *testing.T) {
	var data any

	jsonData, err := json.Marshal(data)

	bodyJSON, err := MakeRequest("GET", "http://localhost:20100/acl/ocorrencia/v1/GetAllOcorrencias", jsonData)
	if err != nil {
		println("[ocorrencia_test.go|Test_GetAllOcorrencias] Erro ao tentar fazer request:" + err.Error())
	}
	msg := bodyJSON["msg"]
	assert.Equal(t, msg, "ok", "[ocorrencia_test.go|Test_GetAllOcorrencias] assert 1")
}

func Test_GetOcorrenciaByID(t *testing.T) {
	db := MakeDBConnection()

	var ocorrenciaid int64
	db.Get(&ocorrenciaid, "select max(ocorrenciaid) from vdaocorrencia;")
	data := struct {
		OcorrenciaID int64
	}{
		OcorrenciaID: ocorrenciaid,
	}

	jsonData, err := json.Marshal(data)
	bodyJSON, err := MakeRequest("POST", "http://localhost:20100/acl/ocorrencia/v1/GetOcorrenciaByID", jsonData)
	if err != nil {
		println("[ocorrencia_test.go|Test_GetOcorrenciaByID] Erro ao tentar fazer request:" + err.Error())
	}
	msg := bodyJSON["msg"]
	assert.Equal(t, msg, "ok", "[ocorrencia_test.go|Test_GetOcorrenciaByID] assert 1")
}

func Test_UpdateOcorrencia(t *testing.T) {
	db := MakeDBConnection()
	{
		//**** Início: Criando um novo registro para ser modificado **//
		var epidemiaid int64
		db.Get(&epidemiaid, "select max(epidemiaid) from vdaepidemia")

		var logradouroid int64
		db.Get(&logradouroid, "select max(logradouroid) from vdalogradouro")

		var bairroid int64
		db.Get(&bairroid, "select max(bairroid) from vdabairro")

		data := mdlOcorrencia.VdaOcorrenciaST{
			Datacadastro:   gofakeit.Date().Format("2006-01-02"),
			Dataocorrencia: gofakeit.Date().Format("2006-01-02 15:04:05"),
			Epidemiaidfk:   epidemiaid,
			Logradouroidfk: logradouroid,
			Numero:         int(gofakeit.Uint8()),
			Bairroidfk:     bairroid,
			Latitude:       gofakeit.Float64Range(-1, 60),
			Longitude:      gofakeit.Float64Range(-1, 60),
		}
		jsonData, err := json.Marshal(data)

		bodyJSON, err := MakeRequest("POST", "http://localhost:20100/acl/ocorrencia/v1/InsertOcorrencia", jsonData)
		if err != nil {
			println("[ocorrencia_test.go|Test_UpdateOcorrencia] Erro ao tentar inserir um registro para ser atualizado:" + err.Error())
		}

		msg := bodyJSON["msg"]
		assert.Equal(t, msg, "ok")
		regReturn := bodyJSON["regReturn"]
		assert.Equal(t, regReturn, float64(1))
		//**** Fim: Criando um novo registro para ser modificado **//
	}

	{
		//**** Início: Atualizando o registro criado **//
		var ocorrenciaid int64
		db.Get(&ocorrenciaid, "select max(ocorrenciaid) from vdaocorrencia")

		var epidemiaid int64
		db.Get(&epidemiaid, "select max(epidemiaid) from vdaepidemia")

		var logradouroid int64
		db.Get(&logradouroid, "select max(logradouroid) from vdalogradouro")

		var bairroid int64
		db.Get(&bairroid, "select max(bairroid) from vdabairro")

		data := mdlOcorrencia.VdaOcorrenciaST{
			Ocorrenciaid:   ocorrenciaid,
			Datacadastro:   gofakeit.Date().Format("2006-01-02"),
			Dataocorrencia: gofakeit.Date().Format("2006-01-02 15:04:05"),
			Epidemiaidfk:   epidemiaid,
			Logradouroidfk: logradouroid,
			Numero:         int(gofakeit.Uint8()),
			Bairroidfk:     bairroid,
			Latitude:       gofakeit.Float64Range(-1, 60),
			Longitude:      gofakeit.Float64Range(-1, 60),
		}
		jsonData, err := json.Marshal(data)

		bodyJSON, err := MakeRequest("PUT", "http://localhost:20100/acl/ocorrencia/v1/UpdateOcorrencia", jsonData)
		if err != nil {
			println("[ocorrencia_test.go|Test_UpdateOcorrencia] Erro ao tentar atualizar registro:" + err.Error())
		}

		msg := bodyJSON["msg"]
		assert.Equal(t, msg, "ok", "[ocorrencia_test.go|Test_UpdateOcorrencia] assert 1")
		regReturn := bodyJSON["regReturn"]
		assert.Equal(t, regReturn, float64(1), "[ocorrencia_test.go|Test_UpdateOcorrencia] assert 2")
		//**** Fim: Atualizando o registro criado **//
	}
}

func Test_DeleteOcorrencia(t *testing.T) {
	db := MakeDBConnection()
	{
		//**** Início: Criando um novo registro para ser REMOVIDO **//
		var epidemiaid int64
		db.Get(&epidemiaid, "select max(epidemiaid) from vdaepidemia")

		var logradouroid int64
		db.Get(&logradouroid, "select max(logradouroid) from vdalogradouro")

		var bairroid int64
		db.Get(&bairroid, "select max(bairroid) from vdabairro")

		data := mdlOcorrencia.VdaOcorrenciaST{
			Datacadastro:   gofakeit.Date().Format("2006-01-02"),
			Dataocorrencia: gofakeit.Date().Format("2006-01-02 15:04:05"),
			Epidemiaidfk:   epidemiaid,
			Logradouroidfk: logradouroid,
			Numero:         int(gofakeit.Uint8()),
			Bairroidfk:     bairroid,
			Latitude:       gofakeit.Float64Range(-1, 60),
			Longitude:      gofakeit.Float64Range(-1, 60),
		}
		jsonData, err := json.Marshal(data)

		bodyJSON, err := MakeRequest("POST", "http://localhost:20100/acl/ocorrencia/v1/InsertOcorrencia", jsonData)
		if err != nil {
			println("[ocorrencia_test.go|Test_DeleteOcorrencia] Erro ao tentar inserir um registro para ser REMOVIDO:" + err.Error())
		}

		msg := bodyJSON["msg"]
		assert.Equal(t, msg, "ok")
		regReturn := bodyJSON["regReturn"]
		assert.Equal(t, regReturn, float64(1))
		//**** Fim: Criando um novo registro para ser REMOVIDO **//
	}

	var ocorrenciaid int64
	db.Get(&ocorrenciaid, "select max(ocorrenciaid) from vdaocorrencia;")
	data := struct {
		OcorrenciaID int64
	}{
		OcorrenciaID: ocorrenciaid,
	}

	jsonData, err := json.Marshal(data)
	bodyJSON, err := MakeRequest("DELETE", "http://localhost:20100/acl/ocorrencia/v1/DeleteOcorrencia", jsonData)
	if err != nil {
		println("[ocorrencia_test.go|Test_DeleteOcorrencia] Erro ao tentar fazer request PARA REMOÇÃO:" + err.Error())
	}
	msg := bodyJSON["msg"]
	assert.Equal(t, msg, "ok", "[ocorrencia_test.go|Test_DeleteOcorrencia] assert 1")

	regReturn := bodyJSON["regReturn"]
	assert.Equal(t, regReturn, float64(1), "[ocorrencia_test.go|Test_DeleteOcorrencia] assert 2")
}
