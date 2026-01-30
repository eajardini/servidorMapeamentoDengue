package model

import (
	"errors"
	database "srvApp/database"
	"strings"
)

type AclGroupST struct {
	Groupid     int64
	Removido    bool
	Codigogroup string
	Tipogroup   string
	Nomegroup   string
}

func GetAllGroups() (any, error) {
	db := database.GetDBConnection()

	query := `
	SELECT *
	from aclgroup 
	where removido = false
	`
	var regReturn []AclGroupST

	err := db.Select(&regReturn, query)

	if err != nil {
		return nil, errors.New("[mdlGroup.go|GetAllGroups] Ocorreu um erro " + err.Error())
	}

	return regReturn, err
}

func GetGroupByID(idPar int64) (any, error) {
	db := database.GetDBConnection()

	query := `
	SELECT *
	from aclGroup 
	where removido = false
		and Groupid = $1
	`
	var regReturn AclGroupST

	err := db.Get(&regReturn, query, idPar)
	if err != nil {
		if regReturn.Groupid == 0 {
			return nil, errors.New("[mdlGroup.go|GetGroupByID] Registro não localizado")
		}
		return nil, errors.New("[mdlGroup.go|GetGroupByID] Ocorreu um erro " + err.Error())
	}

	return regReturn, err
}

func InsertGroup(regPar AclGroupST) (int64, error) {
	db := database.GetDBConnection()

	//
	//values (default, false, :Groupname, 'password', '2022-02-02', NULL, false,	false)
	query := `
	insert into 
  aclgroup (
    groupid, 
    removido, 
    codigogroup, 
    tipogroup, 
    nomegroup
  )
values
  (
    default, 
    :removido, 
    lower(:codigogroup), 
    :tipogroup, 
    lower(:nomegroup)
  )
	`

	tx := db.MustBegin()
	//fmt.Println("***[mdlGroup.go|insertGroup] valor de regPar: ", regPar)
	dmlResult, err := tx.NamedExec(query, regPar)

	if err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key") {
			return 0, errors.New("*** Registro já cadastrado ***")
		} else {
			return -1, errors.New("[mdlGroup.go|InsertGroup] Ocorreu um erro no momento do cadastro:" + err.Error())
		}
	}

	tx.Commit()

	numAffected, _ := dmlResult.RowsAffected()

	return numAffected, nil
}

func UpdateGroup(regPar AclGroupST) (int64, error) {
	db := database.GetDBConnection()

	query := `
	update 
  aclgroup 
	set 
	  removido = :removido,
	  codigogroup = lower(:codigogroup),
	  tipogroup = :tipogroup,
	  nomegroup = lower(:nomegroup)
	where 
	  groupid = :groupid
	`

	tx := db.MustBegin()
	//fmt.Println("***[mdlGroup.go|insertGroup] valor de regPar: ", regPar)
	dmlResult, err := tx.NamedExec(query, regPar)

	if err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key") {
			return 0, errors.New("*** O novo nome do grupo pertence a outro grupo ***")
		} else {
			return -1, errors.New("[mdlGroup.go|UpdateGroup] Ocorreu um erro no momento de atualizar o registro:" + err.Error())
		}
	}

	tx.Commit()

	numAffected, _ := dmlResult.RowsAffected()
	if numAffected == 0 {
		return 0, errors.New("*** Registro não localizado ***")
	}
	return numAffected, nil
}

func DeleteGroup(idPar int64) (int64, error) {

	db := database.GetDBConnection()

	query := `
	update aclGroup
	set removido = true
	where
			Groupid = $1
	`
	tx := db.MustBegin()
	//fmt.Println("***[mdlGroup.go|insertGroup] valor de regPar: ", regPar)
	dmlResult, err := tx.Exec(query, idPar)

	if err != nil {
		tx.Rollback()
		return -1, errors.New("[mdlGroup.go|DeleteGroup] Ocorreu um erro no momento de remover o registro:" + err.Error())

	}

	tx.Commit()

	numAffected, _ := dmlResult.RowsAffected()
	if numAffected == 0 {
		return 0, errors.New("*** Registro não localizado ***")
	}
	return numAffected, nil
}
