package model

import (
	"errors"
	database "srvApp/database"
	"strconv"
	"strings"
)

// Copiar os campos da tabela para cá.
type VdaCidadeST struct {
	CidadeID   int64
	Removido   bool
	NomeCidade string
	EstadoIDFK int64
}

func InsertCidade(regPar VdaCidadeST, userNamePar string) (any, int64, error) {
	tipoNovoRegistro := "Cidade" //@ Substituir aqui pelo tipo do registro
	db := database.GetDBConnection()

	query := `
				insert into 
				vdacidade (
					cidadeid, 
					removido, 
					nomecidade, 
					estadoidfk
				)
				values
				(
					default, 
					false, 
					lower(:nomecidade), 
					:estadoidfk
				);
	`

	tx := db.MustBegin()
	//fmt.Println("***[mdlUser.go|insertUser] valor de regPar: ", regPar)
	dmlResult, err := tx.NamedExec(query, regPar)

	if err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key") {
			return nil, 0, errors.New("*** Registro já cadastrado ***")
		} else {
			return nil, -1, errors.New("[mdCidade.go|InsertCidade] Ocorreu um erro no momento do registro de uma nova " + tipoNovoRegistro + ":" + err.Error())
		}
	}

	logRegistro := database.LogRegistroST{
		Usuario:         userNamePar,
		FuncaoChamadora: "InsertCidade",
		Tabela:          "VdaCidade",
		OperacaoSql:     "insert",
		Descricao:       " O usuário " + userNamePar + " cadastrou uma nova " + tipoNovoRegistro + " de nome:" + regPar.NomeCidade,
	}

	err = database.SetLogRegister(logRegistro, tx)

	if err != nil {
		tx.Rollback()
		return nil, -1, errors.New("[mdCidade.go|InsertCidade] Ocorreu um erro no momento do registro de um novo log para " + tipoNovoRegistro + ":" + err.Error())
	}

	tx.Commit()

	rowsAffected, _ := dmlResult.RowsAffected()
	if rowsAffected == 0 {
		return nil, 0, errors.New("*** Nenhum registro inserido ***")
	}

	return nil, rowsAffected, nil

}

func GetAllCidades(userNamePar string) (any, int64, error) {
	db := database.GetDBConnection()

	query := `
	SELECT cidadeid,removido,nomecidade,estadoidfk 
	FROM vdacidade
	where removido = false;
	`
	var regReturn []VdaCidadeST

	tx := db.MustBegin()

	err := tx.Select(&regReturn, query)

	if err != nil {
		return nil, -1, errors.New("[mdlCidade.go|GetAllCidades] Ocorreu um erro " + err.Error())
	}

	tx.Commit()
	rowsAffected := int64(len(regReturn))
	return regReturn, rowsAffected, err
}

func GetCidadeByID(idPar int64, userNamePar string) (any, int64, error) {
	tipoNovoRegistro := "Cidade" //@ Substituir aqui pelo tipo do registro
	db := database.GetDBConnection()

	query := `
	SELECT cidadeid,removido,nomecidade,estadoidfk 
	FROM vdacidade
	where removido = false
	and cidadeid = $1;
	`
	var regReturn VdaCidadeST

	tx := db.MustBegin()
	err := tx.Get(&regReturn, query, idPar)
	if err != nil {
		if regReturn.CidadeID == 0 {
			return nil, 0, errors.New("[mdlCidade.go|GetCidadeByID] Registro não localizado")
		}
		return nil, -1, errors.New("[mdlCidade.go|GetCidadeByID] Ocorreu um erro " + err.Error())
	}
	{
		//*** Log de atividade: início ***/
		logRegistro := database.LogRegistroST{
			Usuario:         userNamePar,
			FuncaoChamadora: "FFF",
			Tabela:          "VdaCidade",
			OperacaoSql:     "select",
			Descricao:       " O usuário " + userNamePar + " acessou os dados de " + tipoNovoRegistro + " ID:" + strconv.FormatInt(idPar, 10),
		}

		err = database.SetLogRegister(logRegistro, tx)

		if err != nil {
			tx.Rollback()
			return nil, -1, errors.New("[mdCidade.go|GetCidadeByID] Ocorreu um erro no momento do registro de um novo log para " + tipoNovoRegistro + ":" + err.Error())
		}
		//*** Log de atividade: fim ***/
	}
	tx.Commit()
	rowsAffected := int64(0)
	if rowsAffected = regReturn.CidadeID; rowsAffected > 0 {
		rowsAffected = 1
	}
	return regReturn, rowsAffected, err
}

func UpdateCidade(regPar VdaCidadeST, userNamePar string) (any, int64, error) {
	tipoNovoRegistro := "Cidade" //@ Substituir aqui pelo tipo do registro
	db := database.GetDBConnection()

	query := `
	update 
	vdacidade 
	set 	
		nomecidade = lower(:nomecidade),
		estadoidfk = :estadoidfk
	where  removido = false
	and	cidadeid = :cidadeid
	 
	`

	tx := db.MustBegin()
	//fmt.Println("***[mdlCidade.go|UpdateCidade] valor de regPar: ", regPar)
	dmlResult, err := tx.NamedExec(query, regPar)

	if err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key") {
			return nil, 0, errors.New("*** Registro já cadastrado ***")
		} else {
			return nil, -1, errors.New("[mdCidade.go|UpdateCidade] Ocorreu um erro no momento de atualizar o Cidade:" + err.Error())
		}
	}

	if numRow, _ := dmlResult.RowsAffected(); numRow == 0 {
		return nil, 0, errors.New("[mdlCidade.go|UpdateCidade] Registro não localizado")
	}

	{
		//*** Log de atividade: início ***/
		logRegistro := database.LogRegistroST{
			Usuario:         userNamePar,
			FuncaoChamadora: "UpdateCidade",
			Tabela:          "VdaCidade",
			OperacaoSql:     "update",
			Descricao:       "O usuário " + userNamePar + " atualizou os dados de " + tipoNovoRegistro + " ID:" + strconv.FormatInt(regPar.CidadeID, 10),
		}

		err = database.SetLogRegister(logRegistro, tx)

		if err != nil {
			tx.Rollback()

			return nil, -1, errors.New("[mdCidade.go|UpdateCidade] Ocorreu um erro no momento do registro de um novo log para " + tipoNovoRegistro + ":" + err.Error())
		}
		//*** Log de atividade: fim ***/
	}
	tx.Commit()

	numAffected, _ := dmlResult.RowsAffected()

	return nil, numAffected, nil
}

func DeleteCidade(idPar int64, userNamePar string) (any, int64, error) {
	tipoNovoRegistro := "Cidade" //@ Substituir aqui pelo tipo do registro
	db := database.GetDBConnection()

	query := `
	update 
			VdaCidade 
		set 			
			removido = true			
		where 
			cidadeid = $1;
	`
	tx := db.MustBegin()

	dmlResult, err := tx.Exec(query, idPar)

	if err != nil {
		tx.Rollback()
		return nil, -1, errors.New("[mdCidade.go|DeleteCidade] Ocorreu um erro no momento de remover o registro:" + err.Error())

	}
	if numRow, _ := dmlResult.RowsAffected(); numRow == 0 {
		return nil, 0, errors.New("[mdlCidade.go|DeleteCidade] Registro não localizado")
	}
	{
		//*** Log de atividade: início ***/
		logRegistro := database.LogRegistroST{
			Usuario:         userNamePar,
			FuncaoChamadora: "DeleteCidade",
			Tabela:          "VdaCidade",
			OperacaoSql:     "update",
			Descricao:       "O usuário " + userNamePar + " deletou (soft delete) os dados de " + tipoNovoRegistro + " ID:" + strconv.FormatInt(idPar, 10),
		}

		err = database.SetLogRegister(logRegistro, tx)

		if err != nil {
			tx.Rollback()
			return nil, -1, errors.New("[mdCidade.go|DeleteCidade] Ocorreu um erro no momento do registro de um novo log para " + tipoNovoRegistro + ":" + err.Error())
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
