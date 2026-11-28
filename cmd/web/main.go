package main

import (
	"fmt"
	"github.com/golectro/payment-service/internal/command"
	"github.com/golectro/payment-service/internal/config"
)

func main() {
	viper := config.NewViper()
	log := config.NewLogger(viper)
	db := config.NewDatabase(viper, log)
	mongo := config.NewMongoDB(viper, log)
	validate := config.NewValidator(viper)
	redis := config.NewRedis(viper, log)
	kafkaWriter := config.NewKafkaWriter(viper, log)
	app := config.NewGin(viper, log, mongo, redis)
	executor := command.NewCommandExecutor(viper, db)

	config.Bootstrap(&config.BootstrapConfig{
		Viper:       viper,
		Log:         log,
		DB:          db,
		Mongo:       mongo,
		Validate:    validate,
		App:         app,
		Redis:       redis,
		KafkaWriter: kafkaWriter,
	})

	defer kafkaWriter.Close()

	if !executor.Execute(log) {
		return
	}

	webPort := viper.GetInt("PORT")
	if err := app.Run(fmt.Sprintf(":%d", webPort)); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
