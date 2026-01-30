package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"testing"

	mdlUBS "srvApp/apps/ubs/model"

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
		fmt.Printf("[ubs_test.go| MakeDBConnection] Não foi possível fazer conexão ao banco de dados: %s", err)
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
		println("[ubs_test.go|MakeLogin] Erro ao tentar fazer login:" + err.Error())
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	bodyJSON := map[string]any{}
	if err = json.Unmarshal(body, &bodyJSON); err != nil {
		println("[ubs_test.go|MakeLogin] Erro ao tentar mapear JSON:" + err.Error())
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
		println("[ubs_test.go|MakeRequest] Erro ao fazer request para a url: " + urlPar + " - " + err.Error())
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		println("[ubs_test.go|MakeRequest] Erro ao fazer io.ReadAll:" + err.Error())
	}

	bodyJSON := map[string]any{}
	if err = json.Unmarshal(body, &bodyJSON); err != nil {
		println("[ubs_test.go|MakeRequest] Erro ao fazer json.Unmarshal:" + err.Error())
	}

	return bodyJSON, nil
}

// @ Teste de inserção de UBS
func Test_InsertUBS(t *testing.T) {
	db := MakeDBConnection()

	var bairroID int64
	db.Get(&bairroID, "select max(bairroID) from vdabairro")

	data := mdlUBS.UnidBasicaSaudeST{
		CodigoUBS:  gofakeit.Generate("??????######"),
		NomeUBS:    gofakeit.Generate("????????????"),
		BairroIDFK: bairroID,
	}
	jsonData, err := json.Marshal(data)

	bodyJSON, err := MakeRequest("POST", "http://localhost:20100/acl/ubs/v1/InsertUBS", jsonData)
	if err != nil {
		println("[ubs_test.go|Test_InsertUBS] Erro ao tentar fazer request:" + err.Error())
	}

	msg := bodyJSON["msg"]
	assert.Equal(t, "ok", msg)

	regReturn := bodyJSON["rowAffected"]
	assert.Equal(t, float64(1), regReturn)
}

func Test_GetAllUBSs(t *testing.T) {
	var data any

	jsonData, err := json.Marshal(data)

	bodyJSON, err := MakeRequest("GET", "http://localhost:20100/acl/ubs/v1/GetAllUBSs", jsonData)
	if err != nil {
		println("[ubs_test.go|Test_GetAllUBSs] Erro ao tentar fazer request:" + err.Error())
	}
	msg := bodyJSON["msg"]
	assert.Equal(t, msg, "ok", "[ubs_test.go|Test_GetAllUBSs] assert 1")
}

func Test_GetUBSByID(t *testing.T) {
	db := MakeDBConnection()

	var unidbasicasaudeid int64
	db.Get(&unidbasicasaudeid, "select max(unidbasicasaudeid) from vdaunidbasicasaude;")
	data := struct {
		UnidBasicaSaudeID int64
	}{
		UnidBasicaSaudeID: unidbasicasaudeid,
	}

	jsonData, err := json.Marshal(data)
	bodyJSON, err := MakeRequest("POST", "http://localhost:20100/acl/ubs/v1/GetUBSByID", jsonData)
	if err != nil {
		println("[ubs_test.go|Test_GetUBSByID] Erro ao tentar fazer request:" + err.Error())
	}
	msg := bodyJSON["msg"]
	assert.Equal(t, "ok", msg, "[ubs_test.go|Test_GetUBSByID] assert 1")
}

func Test_UpdateUBS(t *testing.T) {
	db := MakeDBConnection()
	{
		//**** Início: Criando um novo registro para ser modificado **//
		var bairroID int64
		db.Get(&bairroID, "select max(bairroID) from vdabairro")

		data := mdlUBS.UnidBasicaSaudeST{
			CodigoUBS:  gofakeit.Generate("??????######"),
			NomeUBS:    gofakeit.Generate("????????????"),
			BairroIDFK: bairroID,
		}
		jsonData, err := json.Marshal(data)

		bodyJSON, err := MakeRequest("POST", "http://localhost:20100/acl/ubs/v1/InsertUBS", jsonData)
		if err != nil {
			println("[ubs_test.go|Test_UpdateUBS] Erro ao tentar inserir um registro para ser atualizado:" + err.Error())
		}

		msg := bodyJSON["msg"]
		assert.Equal(t, "ok", msg)
		rowAffected := bodyJSON["rowAffected"]
		assert.Equal(t, float64(1), rowAffected)
		//**** Fim: Criando um novo registro para ser modificado **//
	}

	{
		//**** Início: Atualizando o registro criado **//
		var unidBasicaSaudeID int64
		db.Get(&unidBasicaSaudeID, "select max(unidBasicaSaudeID) from vdaunidbasicasaude")

		var bairroID int64
		db.Get(&bairroID, "select max(bairroID) from vdabairro")

		data := mdlUBS.UnidBasicaSaudeST{
			UnidBasicaSaudeID: unidBasicaSaudeID,
			CodigoUBS:         gofakeit.Generate("??????######"),
			NomeUBS:           gofakeit.Generate("????????????"),
			BairroIDFK:        bairroID,
		}
		jsonData, err := json.Marshal(data)

		bodyJSON, err := MakeRequest("PUT", "http://localhost:20100/acl/ubs/v1/UpdateUBS", jsonData)
		if err != nil {
			println("[ubs_test.go|Test_UpdateUBS] Erro ao tentar atualizar registro:" + err.Error())
		}

		msg := bodyJSON["msg"]
		assert.Equal(t, "ok", msg, "[ubs_test.go|Test_UpdateUBS] assert 1")
		rowAffected := bodyJSON["rowAffected"]
		assert.Equal(t, float64(1), rowAffected, "[ubs_test.go|Test_UpdateUBS] assert 2")
		//**** Fim: Atualizando o registro criado **//
	}
}

func Test_DeleteUBS(t *testing.T) {
	db := MakeDBConnection()
	{
		//**** Início: Criando um novo registro para ser REMOVIDO **//
		var bairroID int64
		db.Get(&bairroID, "select max(bairroID) from vdabairro")

		data := mdlUBS.UnidBasicaSaudeST{
			CodigoUBS:  gofakeit.Generate("??????######"),
			NomeUBS:    gofakeit.Generate("????????????"),
			BairroIDFK: bairroID,
		}
		jsonData, err := json.Marshal(data)

		bodyJSON, err := MakeRequest("POST", "http://localhost:20100/acl/ubs/v1/InsertUBS", jsonData)
		if err != nil {
			println("[ubs_test.go|Test_DeleteUBS] Erro ao tentar inserir um registro para ser REMOVIDO:" + err.Error())
		}

		msg := bodyJSON["msg"]
		assert.Equal(t, "ok", msg)
		rowAffected := bodyJSON["rowAffected"]
		assert.Equal(t, float64(1), rowAffected)
		//**** Fim: Criando um novo registro para ser REMOVIDO **//
	}

	var unidbasicasaudeid int64
	db.Get(&unidbasicasaudeid, "select max(unidbasicasaudeid) from vdaunidbasicasaude;")
	data := struct {
		UnidBasicaSaudeID int64
	}{
		UnidBasicaSaudeID: unidbasicasaudeid,
	}

	jsonData, err := json.Marshal(data)
	bodyJSON, err := MakeRequest("DELETE", "http://localhost:20100/acl/ubs/v1/DeleteUBS", jsonData)
	if err != nil {
		println("[ubs_test.go|Test_DeleteUBS] Erro ao tentar fazer request PARA REMOÇÃO:" + err.Error())
	}
	msg := bodyJSON["msg"]
	assert.Equal(t, "ok", msg, "[ubs_test.go|Test_DeleteUBS] assert 1")

	rowAffected := bodyJSON["rowAffected"]
	assert.Equal(t, float64(1), rowAffected, "[ubs_test.go|Test_DeleteUBS] assert 2")
}
