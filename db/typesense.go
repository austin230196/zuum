package db

import (
	"log"
	"time"
	"sync"

  "github.com/typesense/typesense-go/v4/typesense"
	"github.com/austin230196/zuum"
)


var (
  typesenseDB *typesense.Client
	dbOnce sync.Once
)


func loadDB(){
	cfg := zuum.GetConfig()
	// if err != nil {
	// 	log.Fatalf("[*] ❌💥 load config error: %s 🙅‍♂️", err.Error())
	// }
	log.Println("[*] 🌐🔌 Connecting to database URL:", cfg.TypesenseURL, "🚦")

	//create api key
	// keySchema := &api.ApiKeySchema{
	// 	Description: "Trip API Key",
	// 	Actions: []string{
	// 		"documents:create",
	//      "documents:read",
	//      "documents:update",
	//      "documents:delete",
	// 		"documents:search",
	// 	},
	// 	Collections: []string{"trips"},
	// }

	client := typesense.NewClient(
		typesense.WithServer(cfg.TypesenseURL),
		typesense.WithAPIKey(cfg.TypesenseAPIKey),
		typesense.WithConnectionTimeout(time.Second * 30),
		typesense.WithCircuitBreakerMaxRequests(100),
		typesense.WithHealthcheckInterval(time.Minute * 2),
		typesense.WithRetryInterval(time.Second * 1),
		typesense.WithNumRetries(60),
	)
	log.Println("[*] 🌐🔌 Typesense Client", *client, "🚦")

	// key, err := client.Keys().Create(ctx, keySchema)
	// if err != nil {
	//    log.Fatalf("[*] ❌💥 create api key error: %s 🙅‍♂️", err.Error())
	// }
	//  log.Println("[*] 🌐🔌 API Key", key, "🚦")

	typesenseDB = client
}


func GetDB() *typesense.Client {
	if(typesenseDB == nil){
		dbOnce.Do(loadDB)
	}

	return typesenseDB
}



