package model

import (
	"errors"
	database "srvApp/database"
	"strings"
)

// Copiar os campos da tabela para cá.
type VdaEpidemiaST struct {
	Epidemiaid   int64
	Removido     bool
	Nomeepidemia string
}

func InsertEpidemia(regPar VdaEpidemiaST) (int64, error) {
	db := database.GetDBConnection()

	query := `
	insert into 
	vdaepidemia (
		epidemiaid, 
		removido, 
		nomeepidemia
	)
values
	(
		default, 
		:removido, 
		lower(:nomeepidemia)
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
			return -1, errors.New("[mdEpidemia.go|InsertEpidemia] Ocorreu um erro no momento do cadastro do bairro:" + err.Error())
		}
	}

	tx.Commit()

	numAffected, _ := dmlResult.RowsAffected()

	return numAffected, nil
}

func GetAllEpidemias() (any, error) {
	db := database.GetDBConnection()

	query := `
	SELECT epidemiaid,removido,nomeepidemia 
	FROM vdaepidemia
	where removido = false;
	`
	var regReturn []VdaEpidemiaST

	err := db.Select(&regReturn, query)

	if err != nil {
		return nil, errors.New("[mdlEpidemia.go|GetAllEpidemias] Ocorreu um erro " + err.Error())
	}

	return regReturn, err

}

func GetEpidemiaByID(idPar int64) (any, error) {
	db := database.GetDBConnection()

	query := `
	SELECT epidemiaid,removido,nomeepidemia 
	FROM vdaepidemia
	where removido = false
		and epidemiaid = $1
	`
	var regReturn VdaEpidemiaST

	err := db.Get(&regReturn, query, idPar)
	if err != nil {
		if regReturn.Epidemiaid == 0 {
			return nil, errors.New("[mdlEpidemia.go|GetEpidemiaByID] Registro não localizado")
		}
		return nil, errors.New("[mdlEpidemia.go|GetEpidemiaByID] Ocorreu um erro " + err.Error())
	}

	return regReturn, err
}

func UpdateEpidemia(regPar VdaEpidemiaST) (int64, error) {
	db := database.GetDBConnection()

	query := `
	update 
    vdaepidemia 
  set 
    removido = :removido,
    nomeepidemia = lower(:nomeepidemia)
  where 
    epidemiaid = :epidemiaid;
	`

	tx := db.MustBegin()
	//fmt.Println("***[mdlEpidemia.go|UpdateEpidemia] valor de regPar: ", regPar)
	dmlResult, err := tx.NamedExec(query, regPar)

	if err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key") {
			return 0, errors.New("*** Registro já cadastrado ***")
		} else {
			return -1, errors.New("[mdEpidemia.go|UpdateEpidemia] Ocorreu um erro no momento de atualizar o bairro:" + err.Error())
		}
	}

	tx.Commit()

	numAffected, _ := dmlResult.RowsAffected()

	return numAffected, nil
}

func DeleteEpidemia(idPar int64) (any, error) {
	db := database.GetDBConnection()

	query := `
	update 
    vdaepidemia 
  set 
    removido = true    
  where 
    epidemiaid = $1;
	`
	tx := db.MustBegin()

	dmlResult, err := tx.Exec(query, idPar)

	if err != nil {
		tx.Rollback()
		return -1, errors.New("[mdEpidemia.go|DeleteEpidemia] Ocorreu um erro no momento de remover o registro:" + err.Error())

	}

	tx.Commit()

	numAffected, _ := dmlResult.RowsAffected()
	if numAffected == 0 {
		return 0, errors.New("*** Registro não localizado ***")
	}
	return numAffected, nil
}
