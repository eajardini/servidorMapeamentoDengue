package database

import (
	"errors"
	"fmt"
	"log"
	config "srvApp/config"
	"time"

	"cloud.google.com/go/civil"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

var (
	db  *sqlx.DB
	err error
)

func InitDatabase(bancoDeDadosConfigPar config.TBancoDeDadosConfig) {

	fmt.Println("[databaseConfig.go| InitDatabase] Conectando com o banco de dados.")

	stringConexaoLocal := fmt.Sprintf("user=%s password=%s dbname=%s host=%s sslmode=%s timezone=%s",
		bancoDeDadosConfigPar.User, bancoDeDadosConfigPar.Password, bancoDeDadosConfigPar.Database,
		bancoDeDadosConfigPar.Host, bancoDeDadosConfigPar.Ssl, bancoDeDadosConfigPar.Timezone)

	db, err = sqlx.Connect("postgres", stringConexaoLocal)

	if err != nil {
		log.Fatalln(err)
		fmt.Printf("[databaseConfig.go| InitDatabase] Não foi possível fazer conexão ao banco de dados: %s", err)
	}

	row := db.QueryRow("SELECT NOW() datahora")
	var datahora string
	err = row.Scan(&datahora)
	fmt.Println("[databaseConfig.go| InitDatabase] Banco de dados conectado com sucesso às ", datahora)
}

func GetDBConnection() *sqlx.DB {
	return db
}

type LogRegistroST struct {
	Logregistroid   string
	DataRegistro    string
	Usuario         string
	FuncaoChamadora string
	Tabela          string
	OperacaoSql     string
	Descricao       string
}

func SetLogRegister(regPar LogRegistroST, txPar *sqlx.Tx) error {
	query := `
	insert into 
  logregistro (
    logregistroid, 
    dataregistro, 
    usuario, 
		funcaochamadora,
    tabela,
		operacaosql, 
    descricao
  )
values
  (
    default, 
    :dataregistro, 
    :usuario, 
		:funcaochamadora,
    :tabela,
		:operacaosql, 
    :descricao
  )
	`
	now := time.Now().Round(0)
	regPar.DataRegistro = civil.DateTimeOf(now).In(time.Local).String()[0:23]
	_, err := txPar.NamedExec(query, regPar)

	if err != nil {
		txPar.Rollback()
		return errors.New("[mdlUser.go|SetLogRegister] Ocorreu um erro no momento de registrar o log da operação:" + err.Error())
	}

	return err
}
