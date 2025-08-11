package main

import (
	"bookmarks/internal/api"
	"bookmarks/internal/auth"
	"bookmarks/internal/config"
	"bookmarks/internal/db"
	"context"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg := config.LoadConfig()

	pool, err := pgxpool.New(context.Background(), cfg.DBSource)
	if err != nil {
		log.Fatal("Cannot connect to database:", err)
	}
	defer pool.Close()

	queries := db.New(pool)

	userHandler := &api.UserHandler{
		DB:     queries,
		Config: cfg,
	}

	bookmarkHandler := &api.BookmarkHandler{
		DB: queries,
	}

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/register", userHandler.Register)
	mux.HandleFunc("POST /api/login", userHandler.Login)

	bookmarkRoutes := http.NewServeMux()
	bookmarkRoutes.HandleFunc("POST /api/bookmarks", bookmarkHandler.CreateBookmark)
	bookmarkRoutes.HandleFunc("GET /api/bookmarks/{id}", bookmarkHandler.GetBookmark)
	bookmarkRoutes.HandleFunc("GET /api/bookmarks", bookmarkHandler.ListBookmarks)
	bookmarkRoutes.HandleFunc("PUT /api/bookmarks/{id}", bookmarkHandler.UpdateBookmark)
	bookmarkRoutes.HandleFunc("DELETE /api/bookmarks/{id}", bookmarkHandler.DeleteBookmark)

	mux.Handle("/api/bookmarks", auth.JWTMiddleware(bookmarkRoutes, cfg.JWTSecret))
	mux.Handle("/api/bookmarks/", auth.JWTMiddleware(bookmarkRoutes, cfg.JWTSecret))

	log.Println("Starting server on", cfg.ServerAddress)
	if err := http.ListenAndServe(cfg.ServerAddress, mux); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
