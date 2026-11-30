package main

import (
	"log"

	ordercmd "tesodev-korpes/OrderService/cmd"
	"tesodev-korpes/pkg"
	"tesodev-korpes/pkg/server"
	"tesodev-korpes/shared/config"
)

func main() {
	dbConf := config.GetDBConfig("dev")

	client, err := pkg.GetMongoClient(dbConf.MongoDuration, dbConf.MongoClientURI)
	if err != nil {
		log.Fatalf("mongo bağlantısı kurulamadı: %v", err)
	}
	log.Println("mongo bağlantısı kuruldu")

	ordercmd.BootOrderService(client, server.New())
}
