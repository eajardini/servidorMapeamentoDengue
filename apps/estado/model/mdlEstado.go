package model

import (
	"errors"
	database "srvApp/database"
	"strconv"
	"strings"
)

// Copiar os campos da tabela para cá.
type VdaEstadoST struct {
	Estadoid   int64
	Removido   bool
	Nomeestado string
	Uf         string
}

func InsertEstado(regPar VdaEstadoST, userNamePar string) (any, int64, error) {
	tipoNovoRegistro := "Estado" //@ Substituir aqui pelo tipo do registro
	db := database.GetDBConnection()

	query := `
	insert into vdaestado (
		estadoid, 
		removido, 
		nomeestado, 
		uf
	)
	values
	(
		default,
		false, 
		lower(:nomeestado), 
		UPPER(:uf)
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
			return nil, -1, errors.New("[mdEstado.go|InsertEstado] Ocorreu um erro no momento do " + tipoNovoRegistro + ":" + err.Error())
		}
	}

	logRegistro := database.LogRegistroST{
		Usuario:         userNamePar,
		FuncaoChamadora: "InsertEstado",
		Tabela:          "vdaestado",
		OperacaoSql:     "insert",
		Descricao:       " O usuário " + userNamePar + " cadastrou um novo " + tipoNovoRegistro + " de nome:" + regPar.Nomeestado,
	}

	err = database.SetLogRegister(logRegistro, tx)

	if err != nil {
		tx.Rollback()
		return nil, -1, errors.New("[mdEstado.go|InsertEstado] Ocorreu um erro no momento do registro de um novo log para " + tipoNovoRegistro + ":" + err.Error())
	}
	//@ Efetiva a transação
	tx.Commit()
	rowsAffected, _ := dmlResult.RowsAffected()
	if rowsAffected == 0 {
		return nil, 0, errors.New("*** Nenhum registro inserido ***")
	}
	return nil, rowsAffected, nil
}

func GetAllEstados(userNamePar string) (any, int64, error) {
	db := database.GetDBConnection()

	query := `
	SELECT estadoid,nomeestado,uf 
	FROM vdaestado
	where removido = false;
	`
	var regReturn []VdaEstadoST

	tx := db.MustBegin()

	err := tx.Select(&regReturn, query)

	if err != nil {
		return nil, -1, errors.New("[mdlEstado.go|GetAllEstados] Ocorreu um erro " + err.Error())
	}

	tx.Commit()
	rowsAffected := int64(len(regReturn))
	return regReturn, rowsAffected, err
}

func GetEstadoByID(idPar int64, userNamePar string) (any, int64, error) {
	tipoNovoRegistro := "Estado" //@ Substituir aqui pelo tipo do registro
	db := database.GetDBConnection()

	query := `
	SELECT estadoid,removido,nomeestado,uf 
	FROM vdaestado
	where removido = false
		and estadoid = $1;
	`
	var regReturn VdaEstadoST

	tx := db.MustBegin()
	err := tx.Get(&regReturn, query, idPar)
	if err != nil {
		if regReturn.Estadoid == 0 {
			return nil, 0, errors.New("[mdlEstado.go|GetEstadoByID] Registro não localizado")
		}
		return nil, -1, errors.New("[mdlEstado.go|GetEstadoByID] Ocorreu um erro " + err.Error())
	}
	{
		//*** Log de atividade: início ***/
		logRegistro := database.LogRegistroST{
			Usuario:         userNamePar,
			FuncaoChamadora: "FFF",
			Tabela:          "vdaestado",
			OperacaoSql:     "select",
			Descricao:       " O usuário " + userNamePar + " acessou os dados de " + tipoNovoRegistro + " ID:" + strconv.FormatInt(idPar, 10),
		}

		err = database.SetLogRegister(logRegistro, tx)

		if err != nil {
			tx.Rollback()
			return nil, -1, errors.New("[mdEstado.go|GetEstadoByID] Ocorreu um erro no momento do registro de um novo log para " + tipoNovoRegistro + ":" + err.Error())
		}
		//*** Log de atividade: fim ***/
	}
	tx.Commit()
	rowsAffected := regReturn.Estadoid
	return regReturn, rowsAffected, err
}

func UpdateEstado(regPar VdaEstadoST, userNamePar string) (any, int64, error) {
	tipoNovoRegistro := "Estado" //@ Substituir aqui pelo tipo do registro
	db := database.GetDBConnection()

	query := `
			update 
			vdaestado 
		set 			
			nomeestado = :nomeestado,
			uf = :uf
		where 
			removido = false and
			estadoid = :estadoid;
	`

	tx := db.MustBegin()
	//fmt.Println("***[mdlEstado.go|UpdateEstado] valor de regPar: ", regPar)
	dmlResult, err := tx.NamedExec(query, regPar)

	if err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key") {
			return nil, 0, errors.New("*** Registro já cadastrado ***")
		} else {
			return nil, -1, errors.New("[mdEstado.go|UpdateEstado] Ocorreu um erro no momento de atualizar o Estado:" + err.Error())
		}
	}
	{
		//*** Log de atividade: início ***/
		logRegistro := database.LogRegistroST{
			Usuario:         userNamePar,
			FuncaoChamadora: "FFF",
			Tabela:          "vdaestado",
			OperacaoSql:     "update",
			Descricao:       "O usuário " + userNamePar + " atualizou os dados de " + tipoNovoRegistro + " ID:" + strconv.FormatInt(int64(regPar.Estadoid), 10),
		}

		err = database.SetLogRegister(logRegistro, tx)

		if err != nil {
			tx.Rollback()
			return nil, -1, errors.New("[mdEstado.go|UpdateEstado] Ocorreu um erro no momento do registro de um novo log para " + tipoNovoRegistro + ":" + err.Error())
		}
		//*** Log de atividade: fim ***/
	}
	tx.Commit()

	rowsAffected, _ := dmlResult.RowsAffected()
	if rowsAffected == 0 {
		return nil, 0, errors.New("*** Nenhum registro atualizado ***")
	}

	return nil, rowsAffected, nil
}

func DeleteEstado(idPar int64, userNamePar string) (any, int64, error) {
	tipoNovoRegistro := "logradouro" //@ Substituir aqui pelo tipo do registro
	db := database.GetDBConnection()

	query := `
	update 
			vdaestado 
		set 			
			removido = false		
		where 
			removido = false and		
			estadoid = $1;
	`
	tx := db.MustBegin()

	dmlResult, err := tx.Exec(query, idPar)

	if err != nil {
		tx.Rollback()
		return nil, -1, errors.New("[mdEstado.go|DeleteEstado] Ocorreu um erro no momento de remover o registro:" + err.Error())

	}
	{
		//*** Log de atividade: início ***/
		logRegistro := database.LogRegistroST{
			Usuario:         userNamePar,
			FuncaoChamadora: "FFF",
			Tabela:          "vdaestado",
			OperacaoSql:     "update",
			Descricao:       "O usuário " + userNamePar + " deletou (soft delete) os dados de " + tipoNovoRegistro + " ID:" + strconv.FormatInt(idPar, 10),
		}

		err = database.SetLogRegister(logRegistro, tx)

		if err != nil {
			tx.Rollback()
			return nil, -1, errors.New("[mdEstado.go|DeleteEstado] Ocorreu um erro no momento do registro de um novo log para " + tipoNovoRegistro + ":" + err.Error())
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
