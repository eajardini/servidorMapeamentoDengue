package model

import (
	"errors"
	database "srvApp/database"
	"srvApp/libSrv"
	"strconv"
	"strings"
)

type AclUsersST struct {
	Userid        int64
	Removido      *bool
	Username      string
	Password      string
	Datacadastro  *string
	Dataexpiracao *string
	Userbloqueado *bool
	Trocarsenha   *bool
}

func GetAllUsers() (any, error) {
	db := database.GetDBConnection()

	query := `
	SELECT *
	from acluser 
	where removido = false
	`
	var regReturn []AclUsersST

	err := db.Select(&regReturn, query)

	if err != nil {
		return nil, errors.New("[mdlUser.go|GetAllUsers] Ocorreu um erro " + err.Error())
	}

	for i, _ := range regReturn {
		regReturn[i].Datacadastro = libSrv.DateReturn(regReturn[i].Datacadastro)
		regReturn[i].Dataexpiracao = libSrv.DateReturn(regReturn[i].Dataexpiracao)

	}

	return regReturn, err

}

func GetUserByID(idPar int64) (any, error) {
	db := database.GetDBConnection()

	query := `
	SELECT *
	from acluser 
	where removido = false
		and Userid = $1
	`
	var regReturn AclUsersST

	err := db.Get(&regReturn, query, idPar)
	if err != nil {
		if regReturn.Userid == 0 {
			return nil, errors.New("[mdlUser.go|GetUserByID] Registro não localizado")
		}
		return nil, errors.New("[mdlUser.go|GetUserByID] Ocorreu um erro " + err.Error())
	}

	regReturn.Datacadastro = libSrv.DateReturn(regReturn.Datacadastro) //&strings.Split(*regReturn.Datacadastro, "T")[0]
	regReturn.Dataexpiracao = libSrv.DateReturn(regReturn.Dataexpiracao)

	return regReturn, err
}

func InsertUser(regPar AclUsersST) (int64, error) {
	db := database.GetDBConnection()

	//
	//values (default, false, :username, 'password', '2022-02-02', NULL, false,	false)
	query := `
	insert into acluser
	values (default, :removido, lower(:username), :password, :datacadastro, :dataexpiracao, :userbloqueado,	:trocarsenha)
	`

	tx := db.MustBegin()
	//fmt.Println("***[mdlUser.go|insertUser] valor de regPar: ", regPar)
	dmlResult, err := tx.NamedExec(query, regPar)

	if err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key") {
			return 0, errors.New("*** Registro já cadastrado ***")
		} else {
			return -1, errors.New("[mdlUser.go|InsertUser] Ocorreu um erro no momento do cadastro:" + err.Error())
		}
	}

	tx.Commit()

	numAffected, _ := dmlResult.RowsAffected()

	return numAffected, nil
}

func UpdateUser(regPar AclUsersST) (int64, error) {
	db := database.GetDBConnection()

	query := `
	update acluser
	set removido = :removido, 
			username = lower(:username), 
			password = :password, 
			datacadastro = :datacadastro, 
			dataexpiracao = :dataexpiracao, 
			userbloqueado = :userbloqueado,	
			trocarsenha = :trocarsenha
	where
			userid = :userid
	`

	tx := db.MustBegin()
	//fmt.Println("***[mdlUser.go|insertUser] valor de regPar: ", regPar)
	dmlResult, err := tx.NamedExec(query, regPar)

	if err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key") {
			return 0, errors.New("*** O username pertence a outro usuário ***")
		} else {
			return -1, errors.New("[mdlUser.go|UpdateUser] Ocorreu um erro no momento de atualizar o registro:" + err.Error())
		}
	}

	tx.Commit()

	numAffected, _ := dmlResult.RowsAffected()
	if numAffected == 0 {
		return 0, errors.New("*** Registro não localizado ***")
	}
	return numAffected, nil
}

func ChangeUserPassword(idPar int64, newPasswordPar string) (int64, error) {

	db := database.GetDBConnection()

	query := `
	update acluser
	set password = $2
	where
			userid = $1
	`
	tx := db.MustBegin()
	//fmt.Println("***[mdlUser.go|insertUser] valor de regPar: ", regPar)
	dmlResult, err := tx.Exec(query, idPar, newPasswordPar)

	if err != nil {
		tx.Rollback()
		return -1, errors.New("[mdlUser.go|ChangeUserPassword] Ocorreu um erro no momento de alterar o password:" + err.Error())

	}

	tx.Commit()

	numAffected, _ := dmlResult.RowsAffected()
	if numAffected == 0 {
		return 0, errors.New("*** Registro não localizado ***")
	}
	return numAffected, nil
}

func DeleteUser(idPar int64) (int64, error) {

	db := database.GetDBConnection()

	query := `
	update acluser
	set removido = true
	where
			userid = $1
	`
	tx := db.MustBegin()
	//fmt.Println("***[mdlUser.go|insertUser] valor de regPar: ", regPar)
	dmlResult, err := tx.Exec(query, idPar)

	if err != nil {
		tx.Rollback()
		return -1, errors.New("[mdlUser.go|DeleteUser] Ocorreu um erro no momento de remover o registro:" + err.Error())

	}

	tx.Commit()

	numAffected, _ := dmlResult.RowsAffected()
	if numAffected == 0 {
		return 0, errors.New("*** Registro não localizado ***")
	}
	return numAffected, nil
}

func InsertUserInGroup(userNamePar string, idUserPar int64, idGroupsPar []int64) error {
	db := database.GetDBConnection()

	//@ limpa os grupos antigo do usuário para nova atribuição
	querydelete := `
  delete from 
		aclusergroup
  where 
		acluseridfk = $1;
`

	query := `
			insert into 
			aclusergroup (
				aclusergroupid, 
				acluseridfk, 
				aclgroupidfk
			)
		values
			(
				default, 
				$1, 
				$2
			)
	`
	//@ Limpa todos os grupos dos usuários
	tx := db.MustBegin()
	//fmt.Println("***[mdlUser.go|insertUser] valor de regPar: ", regPar)
	_, err := tx.Exec(querydelete, idUserPar)

	if err != nil {
		tx.Rollback()
		return errors.New("[mdlUser.go|InsertUserInGroup] Ocorreu um erro no momento de remover todos os grupos dos usuários:" + err.Error())
	}

	var username string //@ A partir da mdlLogradouro.go, esta linhanão eh mais necessária visto que o username é pego do próprio JWT
	tx.Get(&username, "select username from acluser where userid = $1", idUserPar)

	logRegistro := database.LogRegistroST{
		Usuario:         userNamePar,
		FuncaoChamadora: "InsertUserInGroup",
		Tabela:          "aclusergroup",
		OperacaoSql:     "delete",
		Descricao:       "Remoção de todos os grupos do usuário " + username,
	}

	err = database.SetLogRegister(logRegistro, tx)

	if err != nil {
		tx.Rollback()
		return err
	}
	tx.Commit()

	//@ Faz a atribuição de grupos ao usuários
	for i, _ := range idGroupsPar {
		tx = db.MustBegin()

		_, err := tx.Exec(query, idUserPar, idGroupsPar[i])

		if err != nil {

			if strings.Contains(err.Error(), "duplicate key") {
				//return errors.New("*** Registro já cadastrado ***")
				tx.Rollback()
			} else {
				tx.Rollback()
				return errors.New("[mdlUser.go|InsertUserInGroup] Ocorreu um erro no momento de atribuir grupo ao usuário: " + strconv.FormatInt(idGroupsPar[i], 10) + err.Error())
			}
		}

		//@ registro de log
		if err == nil {
			var username, groupname string

			tx.Get(&username, "select username from acluser where userid = $1", idUserPar)
			tx.Get(&groupname, "select nomegroup from aclgroup where groupid = $1", idGroupsPar[i])

			logRegistro := database.LogRegistroST{
				Usuario:         userNamePar,
				FuncaoChamadora: "InsertUserInGroup",
				Tabela:          "aclusergroup",
				OperacaoSql:     "insert",
				Descricao:       "Atribuição do grupo " + groupname + " para o usuário " + username,
			}

			err := database.SetLogRegister(logRegistro, tx)

			if err != nil {
				tx.Rollback()
				return err
			}
		}
		// if numAffected == 0 {
		// 	return errors.New("[mdlUser.go|InsertUserInGroup] Nenhum grupo foi atribuido ao usuário")
		// }
		tx.Commit()
	}

	return nil
}
