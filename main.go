package main

import (
	"database/sql"
	"go-db/api"
	"log/slog"
	"net/http"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	if err := run(); err != nil {
		slog.Error("failed to execute code", "errer", err)
		os.Exit(1)
	}
	slog.Info("all systems offline")
}

func run() error {
	db, err := sql.Open("mysql", "root:iqui1234@/url_shortener_api") //?params multiStatements único comando com o banco de dados roda mais de uma query
	// interpolateParams: parametros "?" serão interpolados com o query string, usado com o multiStatement para ter parametro e mais de uma linha
	if err != nil {
		panic(err)
	}
	db.SetConnMaxLifetime(time.Minute * 3) // Tempo máximo que a conexão pode ficar aberta
	db.SetMaxOpenConns(10)                 // número máximo de conexões abertas
	db.SetMaxIdleConns(10)

	if err := db.Ping(); err != nil {
		panic(err)
	}

	defer db.Close()

	handler := api.NewHandler(db)

	s := http.Server{
		ReadTimeout:  10 * time.Second,
		IdleTimeout:  time.Minute,
		WriteTimeout: 10 * time.Second,
		Addr:         ":8000",
		Handler:      handler,
	}

	if err := s.ListenAndServe(); err != nil {
		return err
	}

	return nil
}
