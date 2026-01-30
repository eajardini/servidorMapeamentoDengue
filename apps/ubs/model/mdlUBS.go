package model

import (
	"errors"
	"fmt"
	database "srvApp/database"
	"strconv"
	"strings"
)

// Copiar os campos da tabela para cá.
type UnidBasicaSaudeST struct {
	UnidBasicaSaudeID int64
	Removido          bool
	CodigoUBS         string
	NomeUBS           string
	BairroIDFK        int64
}

func InsertUBS(regPar UnidBasicaSaudeST, userNamePar string) (any, int64, error) {
	tipoNovoRegistro := "UBS" //@ Substituir aqui pelo tipo do registro
	db := database.GetDBConnection()

	query := `
	insert into 
    vdaunidbasicasaude (
      unidbasicasaudeid, 
      removido, 
      codigoubs, 
      nomeubs, 
      bairroidfk
    )
  values
    (
      default, 
      false, 
      :codigoubs, 
      lower(:nomeubs), 
      :bairroidfk
    );
	`
	fmt.Println("***[mdlUBS.go|insertUBS] valor de regPar: ", regPar)
	tx := db.MustBegin()
	//fmt.Println("***[mdlUser.go|insertUser] valor de regPar: ", regPar)
	dmlResult, err := tx.NamedExec(query, regPar)

	if err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key") {
			return nil, 0, errors.New("*** Registro já cadastrado ***")
		} else {
			return nil, -1, errors.New("[mdUBS.go|InsertUBS] Ocorreu um erro no momento do registro de um novo " + tipoNovoRegistro + ":" + err.Error())
		}
	}

	logRegistro := database.LogRegistroST{
		Usuario:         userNamePar,
		FuncaoChamadora: "InsertUBS",
		Tabela:          "UnidBasicaSaudeST",
		OperacaoSql:     "insert",
		Descricao:       " O usuário " + userNamePar + " cadastrou um novo " + tipoNovoRegistro + " de nome:" + regPar.NomeUBS,
	}

	err = database.SetLogRegister(logRegistro, tx)

	if err != nil {
		tx.Rollback()
		return nil, -1, errors.New("[mdUBS.go|InsertUBS] Ocorreu um erro no momento do registro de um novo log para " + tipoNovoRegistro + ":" + err.Error())
	}

	tx.Commit()

	rowsAffected, _ := dmlResult.RowsAffected()
	if rowsAffected == 0 {
		return nil, 0, errors.New("*** Nenhum registro inserido ***")
	}

	return nil, rowsAffected, nil

}

func GetAllUBSs(userNamePar string) (any, int64, error) {
	tipoNovoRegistro := "UBS" //@ Substituir aqui pelo tipo do registro
	db := database.GetDBConnection()

	query := `
	SELECT unidbasicasaudeid,removido,codigoubs,nomeubs,bairroidfk 
	FROM vdaunidbasicasaude
	where removido = false;
	`
	var regReturn []UnidBasicaSaudeST

	tx := db.MustBegin()

	err := tx.Select(&regReturn, query)

	if err != nil {
		return nil, -1, errors.New("[mdlUBS.go|GetAllUBSs] Ocorreu um erro " + err.Error())
	}

	{
		//*** Log de atividade: início ***/
		logRegistro := database.LogRegistroST{
			Usuario:         userNamePar,
			FuncaoChamadora: "FFF",
			Tabela:          "UnidBasicaSaudeST",
			OperacaoSql:     "select",
			Descricao:       " O usuário " + userNamePar + " acessou todos os dados de " + tipoNovoRegistro,
		}

		err = database.SetLogRegister(logRegistro, tx)

		if err != nil {
			tx.Rollback()
			return nil, -1, errors.New("[mdUBS.go|InsertUBS] Ocorreu um erro no momento do registro de um novo log para " + tipoNovoRegistro + ":" + err.Error())
		}
		//*** Log de atividade: fim ***/
	}

	tx.Commit()
	rowsAffected := int64(len(regReturn))
	return regReturn, rowsAffected, err
}

func GetUBSByID(idPar int64, userNamePar string) (any, int64, error) {
	tipoNovoRegistro := "UBS" //@ Substituir aqui pelo tipo do registro
	db := database.GetDBConnection()

	query := `
	SELECT unidbasicasaudeid,removido,codigoubs,nomeubs,bairroidfk 
	FROM vdaunidbasicasaude
	where removido = false
		and unidbasicasaudeid = $1;
	`
	var regReturn UnidBasicaSaudeST
	println("*** [mdlUBS.go|GetUBSByID] valor de idPar:", idPar)
	tx := db.MustBegin()
	err := tx.Get(&regReturn, query, idPar)
	if err != nil {
		if regReturn.UnidBasicaSaudeID == 0 {
			return nil, 0, errors.New("[mdlUBS.go|GetUBSByID] Registro não localizado")
		}
		return nil, -1, errors.New("[mdlUBS.go|GetUBSByID] Ocorreu um erro " + err.Error())
	}
	{
		//*** Log de atividade: início ***/
		logRegistro := database.LogRegistroST{
			Usuario:         userNamePar,
			FuncaoChamadora: "GetUBSByID",
			Tabela:          "UnidBasicaSaudeST",
			OperacaoSql:     "select",
			Descricao:       " O usuário " + userNamePar + " acessou os dados de " + tipoNovoRegistro + " ID:" + strconv.FormatInt(idPar, 10),
		}

		err = database.SetLogRegister(logRegistro, tx)

		if err != nil {
			tx.Rollback()
			return nil, -1, errors.New("[mdUBS.go|GetUBSByID] Ocorreu um erro no momento do registro de um novo log para " + tipoNovoRegistro + ":" + err.Error())
		}
		//*** Log de atividade: fim ***/
	}
	tx.Commit()
	rowsAffected := regReturn.UnidBasicaSaudeID
	return regReturn, rowsAffected, err
}

func UpdateUBS(regPar UnidBasicaSaudeST, userNamePar string) (any, int64, error) {
	tipoNovoRegistro := "UBS" //@ Substituir aqui pelo tipo do registro
	db := database.GetDBConnection()

	query := `
	update 
		vdaunidbasicasaude 
	set 
		removido = false,
		codigoubs = :codigoubs,
		nomeubs = :nomeubs,
		bairroidfk = :bairroidfk
	where removido = false
	and unidbasicasaudeid = :unidbasicasaudeid;
	`

	tx := db.MustBegin()
	//fmt.Println("***[mdlUBS.go|UpdateUBS] valor de regPar: ", regPar)
	dmlResult, err := tx.NamedExec(query, regPar)

	if err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key") {
			return nil, 0, errors.New("*** Registro já cadastrado ***")
		} else {
			return nil, -1, errors.New("[mdUBS.go|UpdateUBS] Ocorreu um erro no momento de atualizar o UBS:" + err.Error())
		}
	}
	{
		//*** Log de atividade: início ***/
		logRegistro := database.LogRegistroST{
			Usuario:         userNamePar,
			FuncaoChamadora: "FFF",
			Tabela:          "UnidBasicaSaudeST",
			OperacaoSql:     "update",
			Descricao:       "O usuário " + userNamePar + " atualizou os dados de " + tipoNovoRegistro + " ID:" + strconv.FormatInt(regPar.UnidBasicaSaudeID, 10),
		}

		err = database.SetLogRegister(logRegistro, tx)

		if err != nil {
			tx.Rollback()
			return nil, -1, errors.New("[mdUBS.go|UpdateUBS] Ocorreu um erro no momento do registro de um novo log para " + tipoNovoRegistro + ":" + err.Error())
		}
		//*** Log de atividade: fim ***/
	}
	tx.Commit()

	numAffected, _ := dmlResult.RowsAffected()
	if numAffected == 0 {
		return nil, 0, errors.New("*** Registro não localizado ***")
	}

	return nil, numAffected, nil
}

func DeleteUBS(idPar int64, userNamePar string) (any, int64, error) {
	tipoNovoRegistro := "UBS" //@ Substituir aqui pelo tipo do registro
	db := database.GetDBConnection()

	query := `
	update 
			vdaunidbasicasaude
		set 			
			removido = true			
		where removido = false
		and unidbasicasaudeid = $1;
	`
	tx := db.MustBegin()

	dmlResult, err := tx.Exec(query, idPar)

	if err != nil {
		tx.Rollback()
		return nil, -1, errors.New("[mdUBS.go|DeleteUBS] Ocorreu um erro no momento de remover o registro:" + err.Error())

	}
	{
		//*** Log de atividade: início ***/
		logRegistro := database.LogRegistroST{
			Usuario:         userNamePar,
			FuncaoChamadora: "FFF",
			Tabela:          "UnidBasicaSaudeST",
			OperacaoSql:     "update",
			Descricao:       "O usuário " + userNamePar + " deletou (soft delete) os dados de " + tipoNovoRegistro + " ID:" + strconv.FormatInt(idPar, 10),
		}

		err = database.SetLogRegister(logRegistro, tx)

		if err != nil {
			tx.Rollback()
			return nil, -1, errors.New("[mdUBS.go|DeleteUBS] Ocorreu um erro no momento do registro de um novo log para " + tipoNovoRegistro + ":" + err.Error())
		}
		//*** Log de atividade: fim ***/
	}
	tx.Commit()

	numAffected, _ := dmlResult.RowsAffected()
	if numAffected == 0 {
		return nil, 0, errors.New("*** Registro não localizado ***")
	}
	return nil, numAffected, nil
}
