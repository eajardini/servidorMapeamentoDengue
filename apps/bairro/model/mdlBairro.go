package model

import (
	"errors"
	database "srvApp/database"
	"strings"
)

type VdaBairroST struct {
	Bairroid     int64
	Removido     bool
	Codigobairro string
	Nomebairro   string
}

func GetAllBairros() (any, error) {
	db := database.GetDBConnection()

	query := `
	SELECT bairroid,removido,codigobairro,nomebairro 
	FROM vdabairro
	where removido is not null
	`
	var regReturn []VdaBairroST

	err := db.Select(&regReturn, query)

	if err != nil {
		return nil, errors.New("[mdlBairro.go|GetAllBairros] Ocorreu um erro " + err.Error())
	}

	return regReturn, err

}

func GetBairrosByID(idPar int64) (any, error) {
	db := database.GetDBConnection()

	query := `
	SELECT bairroid,removido,codigobairro,nomebairro 
	FROM vdabairro
	where removido is not null
		and	bairroid = $1
	`
	var regReturn VdaBairroST

	err := db.Get(&regReturn, query, idPar)
	if err != nil {
		if regReturn.Bairroid == 0 {
			return nil, errors.New("[mdlBairro.go|GetBairrosByID] Registro não localizado")
		}
		return nil, errors.New("[mdlBairro.go|GetBairrosByID] Ocorreu um erro " + err.Error())
	}

	return regReturn, err
}

func InsertBairro(regPar VdaBairroST) (int64, error) {
	db := database.GetDBConnection()

	query := `
	insert into 
	vdabairro (
		bairroid, 
		removido, 
		codigobairro, 
		nomebairro
	)
values
	(
		default, 
		:removido, 
		lower(:codigobairro), 
		lower(:nomebairro)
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
			return -1, errors.New("[mdBairro.go|InsertBairro] Ocorreu um erro no momento do cadastro do bairro:" + err.Error())
		}
	}

	tx.Commit()

	numAffected, _ := dmlResult.RowsAffected()

	return numAffected, nil

}

func UpdateBairro(regPar VdaBairroST) (int64, error) {
	db := database.GetDBConnection()

	query := `
	update 
	vdabairro 
set 
	removido = :removido,
	codigobairro = lower(:codigobairro),
	nomebairro = lower(:nomebairro)
where 
	bairroid = :bairroid;
	`

	tx := db.MustBegin()
	//fmt.Println("***[mdlBairro.go|UpdateBairro] valor de regPar: ", regPar)
	dmlResult, err := tx.NamedExec(query, regPar)

	if err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key") {
			return 0, errors.New("*** Registro já cadastrado ***")
		} else {
			return -1, errors.New("[mdBairro.go|UpdateBairro] Ocorreu um erro no momento de atualizar o bairro:" + err.Error())
		}
	}

	tx.Commit()

	numAffected, _ := dmlResult.RowsAffected()

	return numAffected, nil
}

func DeleteBairro(idPar int64) (any, error) {
	db := database.GetDBConnection()

	query := `
	update vdabairro 
	set removido = true		
	where bairroid = $1;
	`
	tx := db.MustBegin()

	dmlResult, err := tx.Exec(query, idPar)

	if err != nil {
		tx.Rollback()
		return -1, errors.New("[mdBairro.go|DeleteBairro] Ocorreu um erro no momento de remover o registro:" + err.Error())

	}

	tx.Commit()

	numAffected, _ := dmlResult.RowsAffected()
	if numAffected == 0 {
		return 0, errors.New("*** Registro não localizado ***")
	}
	return numAffected, nil
}
