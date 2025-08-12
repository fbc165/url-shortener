package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"go-db/internal/store/mysqlstore"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-sql-driver/mysql"
)

func NewHandler(db *sql.DB) http.Handler {
	r := chi.NewMux()
	ctx := context.Background()

	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)

	r.Post("/api/short", handlePost(ctx, db))
	r.Get("/{code}", handleGet(ctx, db))

	return r
}

func hasValidScheme(urlStr string) bool {
	return strings.HasPrefix(urlStr, "http://") || strings.HasPrefix(urlStr, "https://")
}

func handlePost(ctx context.Context, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body PostBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			SendJSON(
				w,
				Response{Error: fmt.Sprintf("invalid body: %v", err)},
				http.StatusUnprocessableEntity,
			)
			return
		}

		if _, err := url.Parse(body.URL); err != nil {
			SendJSON(
				w,
				Response{Error: "invalid url"},
				http.StatusBadRequest,
			)
			return
		}

		if !hasValidScheme(body.URL) {
			body.URL = "https://" + body.URL
		}

		slog.Info("URL validada")

		queries := mysqlstore.New(db)

		var code string
		const max_retry = 100
		for i := range max_retry {
			if i == max_retry-1 {
				SendJSON(
					w,
					Response{Error: "a unique url code could not be generated, try again"},
					http.StatusInternalServerError,
				)
			}
			code = Gen_url_code()
			_, err := queries.CreateUrlShortener(ctx, mysqlstore.CreateUrlShortenerParams{
				UserUrl: body.URL,
				Code:    code,
			})

			var me *mysql.MySQLError
			if errors.As(err, &me) && me.Number == 1062 {
				continue
			} else if err != nil {
				panic(err)
			}
			break
		}

		slog.Info("Encurtador criado e inserido no banco de dados")

		if code == "" {
			SendJSON(
				w,
				Response{Data: "url code could not be created"},
				http.StatusInternalServerError,
			)
			return
		}

		SendJSON(
			w,
			Response{Data: fmt.Sprintf("url code %v created successfully for %v", code, body.URL)},
			http.StatusCreated,
		)
	}
}

func handleGet(ctx context.Context, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := chi.URLParam(r, "code")

		queries := mysqlstore.New(db)

		result, err := queries.GetUserUrlByCode(ctx, code)
		if errors.Is(err, sql.ErrNoRows) {
			SendJSON(
				w,
				Response{Error: "url code not found"},
				http.StatusNotFound,
			)
			return
		}

		// sendJSON(
		// 	w,
		// 	Response{Data: original_url},
		// 	http.StatusOK,
		// )
		http.Redirect(w, r, result.UserUrl, http.StatusPermanentRedirect)

	}
}
