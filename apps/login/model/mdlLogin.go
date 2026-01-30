package model

import (
	"errors"
	"fmt"
	database "srvApp/database"
)

func Login(regPar string) (any, error) {
	db := database.GetDBConnection()

	query := `
	SELECT username, password
	from acluser 
	where username = $1
	and removido = false
	`

	type stRegReturn struct {
		Username string
		Password string
	}

	var regReturn []stRegReturn

	err := db.Select(&regReturn, query, regPar)

	if err != nil {
		fmt.Println("[mdlLogin|Login] Erro: ", err.Error())
		return nil, err
	}

	//fmt.Println("[mdlLogin|Login] Valor de regReturn: ", regReturn)
	if len(regReturn) == 0 {
		err := errors.New("[mdlLogin|Login] Usuário ou senha incorreto!")
		return nil, err
	}

	return regReturn, nil

}
