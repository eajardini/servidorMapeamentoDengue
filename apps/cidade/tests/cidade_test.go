package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"testing"

	mdlCidade "srvApp/apps/cidade/model"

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
		fmt.Printf("[cidade_test.go| MakeDBConnection] Não foi possível fazer conexão ao banco de dados: %s", err)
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
		println("[cidade_test.go|MakeLogin] Erro ao tentar fazer login:" + err.Error())
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	bodyJSON := map[string]any{}
	if err = json.Unmarshal(body, &bodyJSON); err != nil {
		println("[cidade_test.go|MakeLogin] Erro ao tentar mapear JSONN:" + err.Error())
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
		println("[cidade_test.go|MakeRequest] Erro ao fazer request para a url: " + urlPar + " - " + err.Error())
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		println("[cidade_test.go|MakeRequest] Erro ao fazer io.ReadAll:" + err.Error())
	}

	bodyJSON := map[string]any{}
	if err = json.Unmarshal(body, &bodyJSON); err != nil {
		println("[cidade_test.go|MakeRequest] Erro ao fazer json.Unmarshal:" + err.Error())
	}

	return bodyJSON, nil
}

// @ Teste de inserção de Cidade
func Test_InsertCidade(t *testing.T) {
	db := MakeDBConnection()

	var estadoid int64
	db.Get(&estadoid, "select max(estadoid) from Vdaestado")

	data := mdlCidade.VdaCidadeST{
		NomeCidade: gofakeit.City(),
		EstadoIDFK: estadoid,
	}
	jsonData, _ := json.Marshal(data)

	bodyJSON, err := MakeRequest("POST", "http://localhost:20100/acl/cidade/v1/InsertCidade", jsonData)
	if err != nil {
		println("[cidade_test.go|Test_InsertCidade] Erro ao tentar fazer request:" + err.Error())
	}

	msg := bodyJSON["msg"]
	assert.Equal(t, msg, "ok")

	regReturn := bodyJSON["rowAffected"]
	assert.Equal(t, float64(1), regReturn)
}

func Test_GetAllCidades(t *testing.T) {
	var data any

	jsonData, err := json.Marshal(data)

	bodyJSON, err := MakeRequest("GET", "http://localhost:20100/acl/cidade/v1/GetAllCidades", jsonData)
	if err != nil {
		println("[cidade_test.go|Test_GetAllCidades] Erro ao tentar fazer request:" + err.Error())
	}
	msg := bodyJSON["msg"]
	assert.Equal(t, msg, "ok", "[cidade_test.go|Test_GetAllCidades] assert 1")
}

func Test_GetCidadeByID(t *testing.T) {
	db := MakeDBConnection()

	var cidadeid int64
	db.Get(&cidadeid, "select max(cidadeid) from vdacidade;")
	data := struct {
		CidadeID int64
	}{
		CidadeID: cidadeid,
	}

	jsonData, err := json.Marshal(data)
	bodyJSON, err := MakeRequest("POST", "http://localhost:20100/acl/cidade/v1/GetCidadeByID", jsonData)
	if err != nil {
		println("[cidade_test.go|Test_GetCidadeByID] Erro ao tentar fazer request:" + err.Error())
	}
	msg := bodyJSON["msg"]
	assert.Equal(t, "ok", msg, "[cidade_test.go|Test_GetCidadeByID] assert 1")
}

func Test_UpdateCidade(t *testing.T) {
	db := MakeDBConnection()
	{
		//**** Início: Criando um novo registro para ser modificado **//
		var estadoid int64
		db.Get(&estadoid, "select max(estadoid) from Vdaestado")

		data := mdlCidade.VdaCidadeST{
			NomeCidade: gofakeit.City(),
			EstadoIDFK: estadoid,
		}
		jsonData, err := json.Marshal(data)

		bodyJSON, err := MakeRequest("POST", "http://localhost:20100/acl/cidade/v1/InsertCidade", jsonData)
		if err != nil {
			println("[cidade_test.go|Test_UpdateCidade] Erro ao tentar inserir um registro para ser atualizado:" + err.Error())
		}

		msg := bodyJSON["msg"]
		assert.Equal(t, "ok", msg)
		rowAffected := bodyJSON["rowAffected"]
		assert.Equal(t, float64(1), rowAffected)
		//**** Fim: Criando um novo registro para ser modificado **//
	}

	{
		//**** Início: Atualizando o registro criado **//
		var cidadeid int64
		db.Get(&cidadeid, "select max(cidadeid) from vdacidade")
		var estadoid int64
		db.Get(&estadoid, "select min(estadoid) from Vdaestado")

		data := mdlCidade.VdaCidadeST{
			CidadeID:   cidadeid,
			NomeCidade: gofakeit.City(),
			EstadoIDFK: estadoid,
		}
		jsonData, _ := json.Marshal(data)

		bodyJSON, err := MakeRequest("PUT", "http://localhost:20100/acl/cidade/v1/UpdateCidade", jsonData)
		if err != nil {
			println("[cidade_test.go|Test_UpdateCidade] Erro ao tentar atualizar registro:" + err.Error())
		}

		msg := bodyJSON["msg"]
		assert.Equal(t, "ok", msg, "[cidade_test.go|Test_UpdateCidade] assert 1")
		rowAffected := bodyJSON["rowAffected"]
		assert.Equal(t, float64(1), rowAffected, "[cidade_test.go|Test_UpdateCidade] assert 2")
		//**** Fim: Atualizando o registro criado **//
	}
}

func Test_DeleteCidade(t *testing.T) {
	db := MakeDBConnection()
	{
		//**** Início: Criando um novo registro para ser REMOVIDO **//
		var estadoid int64
		db.Get(&estadoid, "select max(estadoid) from Vdaestado")

		data := mdlCidade.VdaCidadeST{
			NomeCidade: gofakeit.City(),
			EstadoIDFK: estadoid,
		}
		jsonData, _ := json.Marshal(data)

		bodyJSON, err := MakeRequest("POST", "http://localhost:20100/acl/cidade/v1/InsertCidade", jsonData)
		if err != nil {
			println("[cidade_test.go|Test_UpdateCidade] Erro ao tentar inserir um registro para ser atualizado:" + err.Error())
		}

		msg := bodyJSON["msg"]
		assert.Equal(t, "ok", msg)
		rowAffected := bodyJSON["rowAffected"]
		assert.Equal(t, float64(1), rowAffected)
		//**** Fim: Criando um novo registro para ser REMOVIDO **//
	}

	var cidadeid int64
	db.Get(&cidadeid, "select max(cidadeid) from vdacidade;")
	data := struct {
		CidadeID int64
	}{
		CidadeID: cidadeid,
	}

	jsonData, _ := json.Marshal(data)
	bodyJSON, err := MakeRequest("DELETE", "http://localhost:20100/acl/cidade/v1/DeleteCidade", jsonData)
	if err != nil {
		println("[cidade_test.go|Test_DeleteCidade] Erro ao tentar fazer request PARA REMOÇÃO:" + err.Error())
	}
	msg := bodyJSON["msg"]
	assert.Equal(t, "ok", msg, "[cidade_test.go|Test_DeleteCidade] assert 1")

	rowAffected := bodyJSON["rowAffected"]
	assert.Equal(t, float64(1), rowAffected, "[cidade_test.go|Test_DeleteCidade] assert 2")
}
