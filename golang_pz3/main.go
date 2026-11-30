package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"golang_pz3/internal/repository"
	"golang_pz3/internal/usecase"
	"golang_pz3/internal/web"
)

func run() error {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		return fmt.Errorf("задайте змінну середовища DB_DSN")
	}

	db, err := repository.OpenDatabase(dsn)
	if err != nil {
		return err
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Println("Помилка закриття БД:", err)
		}
	}()

	monumentRepository := repository.NewMonumentRepository(db)
	monumentService := usecase.NewMonumentService(monumentRepository)
	districtRepository := repository.NewDistrictRepository(db)
	districtService := usecase.NewDistrictService(districtRepository)
	styleRepository := repository.NewStyleRepository(db)
	styleService := usecase.NewStyleService(styleRepository)
	architectRepository := repository.NewArchitectRepository(db)
	architectService := usecase.NewArchitectService(architectRepository)
	visitRepository := repository.NewVisitRepository(db)
	visitService := usecase.NewVisitService(visitRepository)
	analyticsRepository := repository.NewAnalyticsRepository(db)
	analyticsService := usecase.NewAnalyticsService(analyticsRepository)
	handler, err := web.NewHandler(monumentService, districtService, styleService, architectService, visitService, analyticsService, "templates/index.html")
	if err != nil {
		return err
	}

	log.Println("Підключення до БД успішне. Відкрийте http://localhost:8181")
	return http.ListenAndServe("127.0.0.1:8181", handler.Routes())
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
