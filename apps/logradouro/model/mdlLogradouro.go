package model

import (
	"errors"
	database "srvApp/database"
	"strconv"
	"strings"
)

// Copiar os campos da tabela para cá.
type VdaLogradouroST struct {
	Logradouroid   int64
	Removido       bool
	Nomelogradouro string
	CidadeIDFK     int64
}

func InsertLogradouro(regPar VdaLogradouroST, userNamePar string) (int64, error) {

	tipoNovoRegistro := "logradouro" //@ Substituir aqui pelo tipo do registro

	db := database.GetDBConnection()

	query := `
	insert into 
	vdalogradouro (
		logradouroid, 
		removido, 
		nomelogradouro,
		cidadeidfk
	)
	values
	(
		default, 
		false, 
		lower(:nomelogradouro),
		:cidadeidfk
	);
	`

	tx := db.MustBegin()
	//fmt.Println("***[mdlUser.go|insertUser] valor de regPar: ", regPar)
	dmlResult, err := tx.NamedExec(query, regPar)

	if err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key") {
			return 0, errors.New("*** Registro já cadastrado ***")
		} else {
			return -1, errors.New("[mdLogradouro.go|InsertLogradouro] Ocorreu um erro no momento do cadastro do " + tipoNovoRegistro + ":" + err.Error())
		}
	}

	{ //*** Log de atividade: início ***/

		logRegistro := database.LogRegistroST{
			Usuario:         userNamePar,
			FuncaoChamadora: "InsertLogradouro",
			Tabela:          "vdalogradouro",
			OperacaoSql:     "insert",
			Descricao:       " O usuário " + userNamePar + " cadastrou um novo " + tipoNovoRegistro + " de nome:" + regPar.Nomelogradouro,
		}
		err = database.SetLogRegister(logRegistro, tx)
		if err != nil {
			tx.Rollback()
			return -1, errors.New("[mdLogradouro.go|InsertLogradouro] Ocorreu um erro no momento do cadastro do " + tipoNovoRegistro + ":" + err.Error())
		}
		//*** Log de atividade: fim ***//
	}
	tx.Commit()
	numAffected, _ := dmlResult.RowsAffected()
	return numAffected, nil
}

func GetAllLogradouros(userNamePar string) (any, error) {
	tipoNovoRegistro := "logradouro" //@ Substituir aqui pelo tipo do registro
	db := database.GetDBConnection()

	query := `
	SELECT logradouroid,removido,nomelogradouro 
	FROM vdalogradouro
	where removido = false;
	`
	var regReturn []VdaLogradouroST

	tx := db.MustBegin()

	err := tx.Select(&regReturn, query)

	if err != nil {
		return nil, errors.New("[mdlLogradouro.go|GetAllLogradouros] Ocorreu um erro " + err.Error())
	}

	//*** Log de atividade: início ***/
	logRegistro := database.LogRegistroST{
		Usuario:         userNamePar,
		FuncaoChamadora: "GetAllLogradouros",
		Tabela:          "vdalogradouro",
		OperacaoSql:     "select",
		Descricao:       " O usuário " + userNamePar + " acessou todos os dados de " + tipoNovoRegistro,
	}
	err = database.SetLogRegister(logRegistro, tx)
	if err != nil {
		tx.Rollback()
		return -1, errors.New("[mdLogradouro.go|GetAllLogradouros] Ocorreu um erro no momento do registro de um novo log para " + tipoNovoRegistro + ":" + err.Error())
	}
	//*** Log de atividade: fim ***/
	tx.Commit()
	return regReturn, err
}

func GetLogradouroByID(idPar int64, userNamePar string) (any, error) {
	tipoNovoRegistro := "logradouro" //@ Substituir aqui pelo tipo do registro
	db := database.GetDBConnection()

	query := `
	SELECT logradouroid,removido,nomelogradouro,cidadeidfk
	FROM vdalogradouro
	where removido = false
		and logradouroid = $1;
	`
	var regReturn VdaLogradouroST

	tx := db.MustBegin()
	err := tx.Get(&regReturn, query, idPar)
	if err != nil {
		if regReturn.Logradouroid == 0 {
			return nil, errors.New("[mdlLogradouro.go|GetLogradouroByID] Registro não localizado")
		}
		return nil, errors.New("[mdlLogradouro.go|GetLogradouroByID] Ocorreu um erro " + err.Error())
	}

	//*** Log de atividade: início ***/
	logRegistro := database.LogRegistroST{
		Usuario:         userNamePar,
		FuncaoChamadora: "GetLogradouroByID",
		Tabela:          "vdalogradouro",
		OperacaoSql:     "select",
		Descricao:       " O usuário " + userNamePar + " acessou os dados de " + tipoNovoRegistro + " ID:" + strconv.FormatInt(idPar, 10),
	}
	err = database.SetLogRegister(logRegistro, tx)
	if err != nil {
		tx.Rollback()
		return -1, errors.New("[mdLogradouro.go|InsertLogradouro] Ocorreu um erro no momento do registro de um novo log para " + tipoNovoRegistro + ":" + err.Error())
	}
	//*** Log de atividade: fim ***/

	tx.Commit()
	return regReturn, err
}

func UpdateLogradouro(regPar VdaLogradouroST, userNamePar string) (int64, error) {
	tipoNovoRegistro := "logradouro" //@ Substituir aqui pelo tipo do registro
	db := database.GetDBConnection()

	query := `
	update vdalogradouro 
	set 
	removido = false,
	nomelogradouro = lower(:nomelogradouro),
	cidadeidfk = :cidadeidfk
	where 
	logradouroid = :logradouroid;
	`

	tx := db.MustBegin()
	//fmt.Println("***[mdlLogradouro.go|UpdateLogradouro] valor de regPar: ", regPar)
	dmlResult, err := tx.NamedExec(query, regPar)

	if err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key") {
			return 0, errors.New("*** Registro já cadastrado ***")
		} else {
			return -1, errors.New("[mdLogradouro.go|UpdateLogradouro] Ocorreu um erro no momento de atualizar o bairro:" + err.Error())
		}
	}

	//*** Log de atividade: início ***/
	logRegistro := database.LogRegistroST{
		Usuario:         userNamePar,
		FuncaoChamadora: "UpdateLogradouro",
		Tabela:          "vdalogradouro",
		OperacaoSql:     "update",
		Descricao:       " O usuário " + userNamePar + " atualizou os dados de " + tipoNovoRegistro + " ID:" + strconv.FormatInt(regPar.Logradouroid, 10),
	}
	err = database.SetLogRegister(logRegistro, tx)
	if err != nil {
		tx.Rollback()
		return -1, errors.New("[mdLogradouro.go|InsertLogradouro] Ocorreu um erro no momento do registro de um novo log para " + tipoNovoRegistro + ":" + err.Error())
	}
	//*** Log de atividade: fim ***/

	tx.Commit()
	numAffected, _ := dmlResult.RowsAffected()
	return numAffected, nil
}

func DeleteLogradouro(idPar int64, userNamePar string) (any, error) {
	tipoNovoRegistro := "logradouro" //@ Substituir aqui pelo tipo do registro
	db := database.GetDBConnection()

	query := `
	update vdalogradouro 
	set 
	removido = true	
	where 
	logradouroid = $1;
	`
	tx := db.MustBegin()
	dmlResult, err := tx.Exec(query, idPar)

	if err != nil {
		tx.Rollback()
		return -1, errors.New("[mdLogradouro.go|DeleteLogradouro] Ocorreu um erro no momento de remover o registro:" + err.Error())

	}

	//*** Log de atividade: início ***/
	logRegistro := database.LogRegistroST{
		Usuario:         userNamePar,
		FuncaoChamadora: "DeleteLogradouro",
		Tabela:          "vdalogradouro",
		OperacaoSql:     "update",
		Descricao:       " O usuário " + userNamePar + " deletou (soft delete) os dados de " + tipoNovoRegistro + " ID:" + strconv.FormatInt(idPar, 10),
	}
	err = database.SetLogRegister(logRegistro, tx)
	if err != nil {
		tx.Rollback()
		return -1, errors.New("[mdLogradouro.go|DeleteLogradouro] Ocorreu um erro no momento do registro de um novo log para " + tipoNovoRegistro + ":" + err.Error())
	}
	//*** Log de atividade: fim ***/

	tx.Commit()
	numAffected, _ := dmlResult.RowsAffected()
	if numAffected == 0 {
		return 0, errors.New("*** Registro não localizado ***")
	}
	return numAffected, nil
}
