//  Biblioteca para leitura do principal arquivo de configuração do SIAD

package config

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
)

// @ principalConfig : estrutara contando variáveis de config do sistema
type TPrincipalConfig struct {
	Modo                    string
	Jwtchave                string
	JwtchaveRefresh         string
	JwtTempoVida            int64
	JwtRefreshTempoVida     int64
	TempoInativoMaximoFront int64
	CaminhoMenuJSON         string
	CaminhoMensagemErroJSON string
	PortServer              string
}

// @ BancoDeDados : estrutura para config do BD
type TBancoDeDadosConfig struct {
	SGBD     string
	Host     string
	User     string
	Port     string
	Ssl      string
	Timezone string
	Database string
	Password string
}

// InitConfigFile : inicializa o arquivo de configuração
func InitConfigFile() (TPrincipalConfig, TBancoDeDadosConfig) {

	var (
		PrincipalConfig    TPrincipalConfig
		BancoDeDadosConfig TBancoDeDadosConfig
	)

	//v := viper.New()
	viper.SetConfigName("srvApp.env")
	viper.AddConfigPath(".")
	viper.SetConfigType("env")
	if err := viper.ReadInConfig(); err != nil {
		fmt.Printf("[configFile.go| InitConfigFile] Não foi possível ler o arquivo de config: %s", err.Error())
		os.Exit(1)
	}

	if err := viper.Unmarshal(&PrincipalConfig); err != nil {
		fmt.Printf("[configFile.go| InitConfigFile] Não foi possível fazer o Unmarshal do PrincipalConfig: %s", err)
		os.Exit(1)
	}

	if err := viper.Unmarshal(&BancoDeDadosConfig); err != nil {
		fmt.Printf("[configFile.go| InitConfigFile] Não foi possível fazer o Unmarshal do BancoDeDadosConfig: %s", err)
		os.Exit(1)
	}

	return PrincipalConfig, BancoDeDadosConfig
}
