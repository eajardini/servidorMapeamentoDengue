package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"testing"

	mdlEstado "srvApp/apps/estado/model"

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
		fmt.Printf("[estado_test.go| MakeDBConnection] Não foi possível fazer conexão ao banco de dados: %s", err)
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
		println("[estado_test.go|MakeLogin] Erro ao tentar fazer login:" + err.Error())
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	bodyJSON := map[string]any{}
	if err = json.Unmarshal(body, &bodyJSON); err != nil {
		println("[estado_test.go|MakeLogin] Erro ao tentar mapear JSONN:" + err.Error())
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
		println("[estado_test.go|MakeRequest] Erro ao fazer request para a url: " + urlPar + " - " + err.Error())
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		println("[estado_test.go|MakeRequest] Erro ao fazer io.ReadAll:" + err.Error())
	}

	bodyJSON := map[string]any{}
	if err = json.Unmarshal(body, &bodyJSON); err != nil {
		println("[estado_test.go|MakeRequest] Erro ao fazer json.Unmarshal:" + err.Error())
	}

	return bodyJSON, nil
}

// @ Teste de inserção de Estado
func Test_InsertEstado(t *testing.T) {

	nomeEstado := gofakeit.Date().Format("2006-01-02 15:04:05")
	ufDisponiveis := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p", "q", "r", "s", "t", "u", "v", "w", "x", "y", "z", "1", "2", "3", "4", "5", "6", "7", "8", "9", "0"}
	uf := gofakeit.RandomString(ufDisponiveis) + gofakeit.RandomString(ufDisponiveis)
	// println("***[estado_test.go|Test_InsertEstado] Valor de UF", uf)
	data := mdlEstado.VdaEstadoST{
		Nomeestado: nomeEstado,
		Uf:         uf,
	}
	jsonData, err := json.Marshal(data)

	bodyJSON, err := MakeRequest("POST", "http://localhost:20100/acl/estado/v1/InsertEstado", jsonData)
	if err != nil {
		println("[estado_test.go|Test_InsertEstado] Erro ao tentar fazer request:" + err.Error())
	}

	msg := bodyJSON["msg"]
	assert.Equal(t, msg, "ok", "[estado_test.go|Test_InsertEstado] assert 1")
	rowAffected := bodyJSON["rowAffected"]
	assert.GreaterOrEqual(t, rowAffected, float64(1), "[estado_test.go|Test_InsertEstado] assert 2 Não foi possível inserir o registro")
}

func Test_GetAllEstados(t *testing.T) {
	var data any

	jsonData, err := json.Marshal(data)

	bodyJSON, err := MakeRequest("GET", "http://localhost:20100/acl/estado/v1/GetAllEstados", jsonData)
	if err != nil {
		println("[estado_test.go|Test_GetAllEstados] Erro ao tentar fazer request:" + err.Error())
	}
	msg := bodyJSON["msg"]
	assert.Equal(t, msg, "ok", "[estado_test.go|Test_GetAllEstados] assert 1")
}

func Test_GetEstadoByID(t *testing.T) {
	db := MakeDBConnection()

	var estadoid int64
	db.Get(&estadoid, "select max(estadoid) from vdaestado;")
	data := struct {
		EstadoID int64
	}{
		EstadoID: estadoid,
	}

	jsonData, err := json.Marshal(data)
	bodyJSON, err := MakeRequest("POST", "http://localhost:20100/acl/estado/v1/GetEstadoByID", jsonData)
	if err != nil {
		println("[estado_test.go|Test_GetEstadoByID] Erro ao tentar fazer request:" + err.Error())
	}
	msg := bodyJSON["msg"]
	assert.Equal(t, msg, "ok", "[estado_test.go|Test_GetEstadoByID] assert 1")
}

func Test_UpdateEstado(t *testing.T) {
	db := MakeDBConnection()
	{
		//**** Início: Criando um novo registro para ser modificado **//

		nomeEstado := gofakeit.Date().Format("2006-01-02 15:04:05")
		ufDisponiveis := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p", "q", "r", "s", "t", "u", "v", "w", "x", "y", "z", "1", "2", "3", "4", "5", "6", "7", "8", "9", "0"}
		uf := gofakeit.RandomString(ufDisponiveis) + gofakeit.RandomString(ufDisponiveis)
		// println("***[estado_test.go|Test_InsertEstado] Valor de UF", uf)
		data := mdlEstado.VdaEstadoST{
			Nomeestado: nomeEstado,
			Uf:         uf,
		}
		jsonData, err := json.Marshal(data)

		bodyJSON, err := MakeRequest("POST", "http://localhost:20100/acl/estado/v1/InsertEstado", jsonData)
		if err != nil {
			println("[estado_test.go|Test_UpdateEstado] Erro ao tentar inserir um registro para ser atualizado:" + err.Error())
		}

		msg := bodyJSON["msg"]
		assert.Equal(t, msg, "ok", "[estado_test.go|Test_UpdateEstado] assert 1")
		rowAffected := bodyJSON["rowAffected"]
		assert.GreaterOrEqual(t, rowAffected, float64(1), "[estado_test.go|Test_UpdateEstado] assert 2 Não foi possível inserir para  atualizar o registro")
		//**** Fim: Criando um novo registro para ser modificado **//
	}

	{
		//**** Início: Atualizando o registro criado **//
		var estadoid int64
		db.Get(&estadoid, "select max(estadoid) from vdaestado")

		nomeEstado := gofakeit.Date().Format("2006-01-02 15:04:05")
		ufDisponiveis := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p", "q", "r", "s", "t", "u", "v", "w", "x", "y", "z", "1", "2", "3", "4", "5", "6", "7", "8", "9", "0"}
		uf := gofakeit.RandomString(ufDisponiveis) + gofakeit.RandomString(ufDisponiveis)
		// println("***[estado_test.go|Test_InsertEstado] Valor de UF", uf)
		data := mdlEstado.VdaEstadoST{
			Estadoid:   estadoid,
			Nomeestado: nomeEstado,
			Uf:         uf,
		}

		jsonData, err := json.Marshal(data)

		bodyJSON, err := MakeRequest("PUT", "http://localhost:20100/acl/estado/v1/UpdateEstado", jsonData)
		if err != nil {
			println("[estado_test.go|Test_UpdateEstado] Erro ao tentar atualizar registro:" + err.Error())
		}

		msg := bodyJSON["msg"]
		assert.Equal(t, "ok", msg, "[estado_test.go|Test_UpdateEstado] assert 1")
		rowAffected := bodyJSON["rowAffected"]
		assert.GreaterOrEqual(t, rowAffected, float64(1), "[estado_test.go|Test_UpdateEstado] assert 2 Não foi possível atualizar o registro")
		//**** Fim: Atualizando o registro criado **//
	}
}

func Test_DeleteEstado(t *testing.T) {
	db := MakeDBConnection()
	{
		//**** Início: Criando um novo registro para ser modificado **//

		nomeEstado := gofakeit.Date().Format("2006-01-02 15:04:05")
		ufDisponiveis := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p", "q", "r", "s", "t", "u", "v", "w", "x", "y", "z", "1", "2", "3", "4", "5", "6", "7", "8", "9", "0"}
		uf := gofakeit.RandomString(ufDisponiveis) + gofakeit.RandomString(ufDisponiveis)
		// println("***[estado_test.go|Test_InsertEstado] Valor de UF", uf)
		data := mdlEstado.VdaEstadoST{
			Nomeestado: nomeEstado,
			Uf:         uf,
		}
		jsonData, err := json.Marshal(data)

		bodyJSON, err := MakeRequest("POST", "http://localhost:20100/acl/estado/v1/InsertEstado", jsonData)
		if err != nil {
			println("[estado_test.go|Test_UpdateEstado] Erro ao tentar inserir um registro para ser atualizado:" + err.Error())
		}

		msg := bodyJSON["msg"]
		assert.Equal(t, "ok", msg, "[estado_test.go|Test_DeleteEstado] assert 1")
		rowAffected := bodyJSON["rowAffected"]
		assert.GreaterOrEqual(t, rowAffected, float64(1), "[estado_test.go|Test_DeleteEstado] assert 2 Não foi possível inserir para  remover o registro")
		//**** Fim: Criando um novo registro para ser modificado **//
	}

	var estadoid int64
	db.Get(&estadoid, "select max(estadoid) from vdaestado;")
	data := struct {
		EstadoID int64
	}{
		EstadoID: estadoid,
	}

	jsonData, err := json.Marshal(data)
	bodyJSON, err := MakeRequest("DELETE", "http://localhost:20100/acl/estado/v1/DeleteEstado", jsonData)
	if err != nil {
		println("[estado_test.go|Test_DeleteEstado] Erro ao tentar fazer request PARA REMOÇÃO:" + err.Error())
	}
	msg := bodyJSON["msg"]
	assert.Equal(t, "ok", msg, "[estado_test.go|Test_DeleteEstado] assert 3")

	rowAffected := bodyJSON["rowAffected"]
	assert.GreaterOrEqual(t, rowAffected, float64(1), "[estado_test.go|Test_DeleteEstado] assert 4 Não foi possível remover um registro")
}
