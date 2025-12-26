//go:generate swag init -d "./,../../pkg/api/controller/user,../../pkg/model,../../internal/erroring" -o "../../docs" -ot "go,json" --instanceName user
package main

import (
	"financial-bi/pkg/api/server"
	"financial-bi/pkg/bootstrap"
	"flag"
	"strings"

	_ "ariga.io/atlas-go-sdk/atlasexec"
)

// main function for API server
//
//	@securityDefinitions.apikey	Bearer
//	@in							header
//	@name						Authorization
//	@externalDocs.description	Repository
//	@externalDocs.url			https://gitlab.ecoex.ir/phinix/finance/backend
func main() {
	const (
		api  string = "api"
		jobs string = "jobs"
	)
	t := flag.String("type", api, "use one of: "+strings.Join(
		[]string{
			api,
			jobs,
		}, ", "))
	flag.Parse()
	app := bootstrap.New(*t) // Bootstrap app dependencies
	apiMain(app)
	//switch *t {
	//case api:
	//	apiMain(app)
	//case jobs:
	//	jobsMain(app)
	//default:
	//	fmt.Println("use one of valid type")
	//}
}

// apiMain function for API server
//

//	@securityDefinitions.apikey	Bearer
//	@in							header
//	@name						Authorization
//	@externalDocs.description	Repository
//
// tou@externalDocs.url			https://gitlab.ecoex.ir/phinix/finance/backend
func apiMain(app *bootstrap.Bootstrap) {
	s := server.New(app.Env, app.Echo, app.DB)

	// User APIs
	s.SetupUser()

	// Admin APIs
	//s.SetupAdmin()

	s.Start()
}
