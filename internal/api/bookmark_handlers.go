package api

import (
	"bookmarks/internal/auth"
	"bookmarks/internal/db"
	"bookmarks/internal/models"
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"
)

type BookmarkHandler struct {
	DB *db.Queries
}

func (h *BookmarkHandler) CreateBookmark(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(auth.UserIDKey).(int64)

	var req models.Bookmark
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	bookmark, err := h.DB.CreateBookmark(context.Background(), db.CreateBookmarkParams{
		UserID: userID,
		Url:    req.URL,
		Title:  req.Title,
		Notes:  pgtype.Text{String: req.Notes, Valid: req.Notes != ""},
	})
	
	if err != nil {
		http.Error(w, "Failed to create bookmark", http.StatusInternalServerError)
		return
	}

	for _, tagName := range req.Tags {
		tag, err := h.DB.CreateTag(context.Background(), tagName.Name)
		if err != nil {
			continue
		}
		h.DB.AddTagToBookmark(context.Background(), db.AddTagToBookmarkParams{
			BookmarkID: bookmark.ID,
			TagID:      tag.ID,
		})
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(bookmark)
}

func (h *BookmarkHandler) GetBookmark(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(auth.UserIDKey).(int64)
	id, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)

	bookmark, err := h.DB.GetBookmark(context.Background(), db.GetBookmarkParams{ID: id, UserID: userID})
	if err != nil {
		http.Error(w, "Bookmark not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(bookmark)
}

func (h *BookmarkHandler) ListBookmarks(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(auth.UserIDKey).(int64)
	bookmarks, err := h.DB.ListBookmarks(context.Background(), userID)
	if err != nil {
		http.Error(w, "Failed to list bookmarks", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(bookmarks)
}

func (h *BookmarkHandler) UpdateBookmark(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(auth.UserIDKey).(int64)
	id, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)

	var req models.Bookmark
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	bookmark, err := h.DB.UpdateBookmark(context.Background(), db.UpdateBookmarkParams{
		ID:     id,
		Url:    req.URL,
		Title:  req.Title,
		Notes:  pgtype.Text{String: req.Notes, Valid: req.Notes != ""},
		UserID: userID,
	})
	if err != nil {
		http.Error(w, "Failed to update bookmark", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(bookmark)
}

func (h *BookmarkHandler) DeleteBookmark(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(auth.UserIDKey).(int64)
	id, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)

	err := h.DB.DeleteBookmark(context.Background(), db.DeleteBookmarkParams{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		http.Error(w, "Failed to delete bookmark", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
