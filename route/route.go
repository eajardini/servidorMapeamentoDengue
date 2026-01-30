package route

import (
	"net/http"
	config "srvApp/config"
	database "srvApp/database"

	ctlBairro "srvApp/apps/bairro/controller"
	ctlCidade "srvApp/apps/cidade/controller"
	ctlEpidemia "srvApp/apps/epidemia/controller"
	ctlEstado "srvApp/apps/estado/controller"
	ctlGroup "srvApp/apps/group/controller"
	ctlLogin "srvApp/apps/login/controller"
	ctlLogradouro "srvApp/apps/logradouro/controller"
	ctlOcorrencia "srvApp/apps/ocorrencia/controller"
	ctlUBS "srvApp/apps/ubs/controller"
	ctlUser "srvApp/apps/user/controller"

	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

var (
	PrincipalConfig    config.TPrincipalConfig
	BancoDeDadosConfig config.TBancoDeDadosConfig
)

func InitRoute() {
	//@ Carrega a configuração inicial
	PrincipalConfig, BancoDeDadosConfig = config.InitConfigFile()

	//@ Configura o BD
	database.InitDatabase(BancoDeDadosConfig)

	// fmt.Println("[srvApp|main] Valor de DB: ", DB.DriverName())

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "Servidor Acl!")
	})

	//@ login
	e.POST("/login", ctlLogin.Login)

	//@ Segurança: usada para renovar um token de um usuário já logado cujo o token esteja para vencer
	seguranca := e.Group("/seguranca")
	seguranca.Use(echojwt.JWT([]byte(PrincipalConfig.JwtchaveRefresh)))
	seguranca.POST("/JwtRefreshToken", ctlLogin.JwtRefreshToken)

	//@ Usuários
	//u := e.Group("/usuarios")

	aclUserV1 := e.Group("/acl/user/v1")
	aclUserV1.Use(echojwt.JWT([]byte(PrincipalConfig.Jwtchave)))

	aclUserV1.GET("/GetAllUsers", ctlUser.GetAllUsers)
	aclUserV1.POST("/GetUserByID", ctlUser.GetUserByID)
	aclUserV1.POST("/InsertUser", ctlUser.InsertUser)
	aclUserV1.POST("/InsertUserInGroup", ctlUser.InsertUserInGroup)
	aclUserV1.PUT("/UpdateUser", ctlUser.UpdateUser)
	aclUserV1.PUT("/ChangeUserPassword", ctlUser.ChangeUserPassword)
	aclUserV1.DELETE("/DeleteUser", ctlUser.DeleteUser)

	aclGroupV1 := e.Group("/acl/group/v1")
	aclUserV1.Use(echojwt.JWT([]byte(PrincipalConfig.Jwtchave)))

	aclGroupV1.GET("/GetAllGroups", ctlGroup.GetAllGroups)
	aclGroupV1.POST("/GetGroupByID", ctlGroup.GetGroupByID)
	aclGroupV1.POST("/InsertGroup", ctlGroup.InsertGroup)
	aclGroupV1.PUT("/UpdateGroup", ctlGroup.UpdateGroup)
	aclGroupV1.DELETE("/DeleteGroup", ctlGroup.DeleteGroup)

	vdadBairroV1 := e.Group("/acl/bairro/v1")
	vdadBairroV1.Use(echojwt.JWT([]byte(PrincipalConfig.Jwtchave)))

	vdadBairroV1.GET("/GetAllBairros", ctlBairro.GetAllBairros)
	vdadBairroV1.POST("/GetBairrosByID", ctlBairro.GetBairrosByID)
	vdadBairroV1.POST("/InsertBairro", ctlBairro.InsertBairro)
	vdadBairroV1.PUT("/UpdateBairro", ctlBairro.UpdateBairro)
	vdadBairroV1.DELETE("/DeleteBairro", ctlBairro.DeleteBairro)

	VdaEpidemiaV1 := e.Group("/acl/epidemia/v1")
	VdaEpidemiaV1.Use(echojwt.JWT([]byte(PrincipalConfig.Jwtchave)))

	VdaEpidemiaV1.POST("/InsertEpidemia", ctlEpidemia.InsertEpidemia)
	VdaEpidemiaV1.GET("/GetAllEpidemias", ctlEpidemia.GetAllEpidemias)
	VdaEpidemiaV1.POST("/GetEpidemiaByID", ctlEpidemia.GetEpidemiaByID)
	VdaEpidemiaV1.PUT("/UpdateEpidemia", ctlEpidemia.UpdateEpidemia)
	VdaEpidemiaV1.DELETE("/DeleteEpidemia", ctlEpidemia.DeleteEpidemia)

	LogradouroV1 := e.Group("/acl/logradouro/v1")
	LogradouroV1.Use(echojwt.JWT([]byte(PrincipalConfig.Jwtchave)))

	LogradouroV1.POST("/InsertLogradouro", ctlLogradouro.InsertLogradouro)
	LogradouroV1.GET("/GetAllLogradouros", ctlLogradouro.GetAllLogradouros)
	LogradouroV1.POST("/GetLogradouroByID", ctlLogradouro.GetLogradouroByID)
	LogradouroV1.PUT("/UpdateLogradouro", ctlLogradouro.UpdateLogradouro)
	LogradouroV1.DELETE("/DeleteLogradouro", ctlLogradouro.DeleteLogradouro)

	OcorrenciaV1 := e.Group("/acl/ocorrencia/v1")
	OcorrenciaV1.Use(echojwt.JWT([]byte(PrincipalConfig.Jwtchave)))

	OcorrenciaV1.POST("/InsertOcorrencia", ctlOcorrencia.InsertOcorrencia)
	OcorrenciaV1.GET("/GetAllOcorrencias", ctlOcorrencia.GetAllOcorrencias)
	OcorrenciaV1.GET("/GetGeoAddress", ctlOcorrencia.GetGeoAddress)
	OcorrenciaV1.POST("/GetOcorrenciaByID", ctlOcorrencia.GetOcorrenciaByID)
	OcorrenciaV1.PUT("/UpdateOcorrencia", ctlOcorrencia.UpdateOcorrencia)
	OcorrenciaV1.DELETE("/DeleteOcorrencia", ctlOcorrencia.DeleteOcorrencia)

	//****** Estado  *******//
	EstadoV1 := e.Group("/acl/estado/v1")
	EstadoV1.Use(echojwt.JWT([]byte(PrincipalConfig.Jwtchave)))

	EstadoV1.POST("/InsertEstado", ctlEstado.InsertEstado)
	EstadoV1.GET("/GetAllEstados", ctlEstado.GetAllEstados)
	EstadoV1.POST("/GetEstadoByID", ctlEstado.GetEstadoByID)
	EstadoV1.PUT("/UpdateEstado", ctlEstado.UpdateEstado)
	EstadoV1.DELETE("/DeleteEstado", ctlEstado.DeleteEstado)

	//****** UBS  *******//
	UBSV1 := e.Group("/acl/ubs/v1")
	UBSV1.Use(echojwt.JWT([]byte(PrincipalConfig.Jwtchave)))

	UBSV1.POST("/InsertUBS", ctlUBS.InsertUBS)
	UBSV1.GET("/GetAllUBSs", ctlUBS.GetAllUBSs)
	UBSV1.POST("/GetUBSByID", ctlUBS.GetUBSByID)
	UBSV1.PUT("/UpdateUBS", ctlUBS.UpdateUBS)
	UBSV1.DELETE("/DeleteUBS", ctlUBS.DeleteUBS)

	//****** UBS  *******//
	CidadeV1 := e.Group("/acl/cidade/v1")
	CidadeV1.Use(echojwt.JWT([]byte(PrincipalConfig.Jwtchave)))

	CidadeV1.POST("/InsertCidade", ctlCidade.InsertCidade)
	CidadeV1.GET("/GetAllCidades", ctlCidade.GetAllCidades)
	CidadeV1.POST("/GetCidadeByID", ctlCidade.GetCidadeByID)
	CidadeV1.PUT("/UpdateCidade", ctlCidade.UpdateCidade)
	CidadeV1.DELETE("/DeleteCidade", ctlCidade.DeleteCidade)

	e.Logger.Fatal(e.Start(PrincipalConfig.PortServer))
	// return e
}
