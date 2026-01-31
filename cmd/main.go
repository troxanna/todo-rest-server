package main

import (
	"log"
	"os"

	env "github.com/joho/godotenv"
	viper "github.com/spf13/viper"
	todo "github.com/troxanna/todo-rest-server/pkg"
	handler "github.com/troxanna/todo-rest-server/pkg/handler"
	repository "github.com/troxanna/todo-rest-server/pkg/repository"
	service "github.com/troxanna/todo-rest-server/pkg/service"
)

func main() {
	if err := initConfig(); err != nil {
		log.Fatalln("initConfig error")
	}
	if err := env.Load(); err != nil {
		log.Fatalln("ENV load error")
	}

	db, err := repository.NewPostgresDB(repository.Config{
		Host:		viper.GetString("db.host"),
		Port:		viper.GetString("db.port"),
		Username:	viper.GetString("db.username"),
		DBName:		viper.GetString("db.dbname"),
		SSLMode:	viper.GetString("db.sslmode"),
		Password: 	os.Getenv("DB_PASSWORD"),
	})
	if err != nil {
		log.Fatalln("DB run error")
	}
	rep := repository.NewRepository(db)
	service := service.NewService(rep)
	handler := handler.NewHandler(service)
	srv := new(todo.Server)
	if err := srv.Run(viper.GetString("port"), handler.InitRoutes()); err != nil {
		log.Fatal()
	}
}

func initConfig() error {
	viper.AddConfigPath("configs")
	viper.SetConfigName("config")
	return viper.ReadInConfig()
}