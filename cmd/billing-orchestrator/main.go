package main

import (
	"database/sql"
	"log"

	appconfig "github.com/d4vz/golang-kafka/cmd/billing-orchestrator/config"
	"github.com/d4vz/golang-kafka/cmd/billing-orchestrator/handlers"
	billingorchestrator "github.com/d4vz/golang-kafka/internal/billing-orchestrator"
	"github.com/d4vz/golang-kafka/internal/config"
	"github.com/d4vz/golang-kafka/internal/group/mysql"
	"github.com/d4vz/golang-kafka/pkg/http/inventory"
	"github.com/d4vz/golang-kafka/pkg/messaging"
	"github.com/d4vz/golang-kafka/pkg/web"
)

func main() {
	config := config.Load[appconfig.Config]("billing-orchestrator")
	r := web.NewRouter()

	db := configureDatabase(config)
	defer db.Close()

	groupRepository := mysql.NewRepository(db)
	inventoryClient := inventory.NewInventoryHTTPClient(config.Inventory.URL)

	publisher := messaging.NewKafkaPublisher(messaging.KafkaConfig{
		Brokers: config.Kafka.Brokers,
		Topic:   config.Kafka.DefaultTopic,
	})

	service := billingorchestrator.NewService(inventoryClient, groupRepository, publisher)
	handlers := handlers.NewHandlers(*service)

	r.Get("/", handlers.HealthCheck)
	r.Post("/sales/{inventory_id}", handlers.ProcessSale)

	server := web.NewServer(config.Port, r)
	server.ListenAndServe()
}

func configureDatabase(config appconfig.Config) *sql.DB {
	db, err := sql.Open("mysql", config.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	return db
}
