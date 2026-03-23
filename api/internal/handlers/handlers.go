package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/yuhonas/free-exercise-db-ru/api/internal/models"
	"github.com/yuhonas/free-exercise-db-ru/api/internal/storage"
)

type Handler struct {
	store *storage.Store
}

func New(store *storage.Store) *Handler {
	return &Handler{store: store}
}

// Health godoc
// GET /health
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":    "ok",
		"exercises": h.store.Count(),
	})
}

// ListExercises godoc
// GET /exercises?muscle=&level=&category=&equipment=&search=&lang=
func (h *Handler) ListExercises(w http.ResponseWriter, r *http.Request) {
	p := models.FilterParams{
		Muscle:    r.URL.Query().Get("muscle"),
		Level:     r.URL.Query().Get("level"),
		Category:  r.URL.Query().Get("category"),
		Equipment: r.URL.Query().Get("equipment"),
		Search:    r.URL.Query().Get("search"),
		Lang:      r.URL.Query().Get("lang"),
	}

	exercises := h.store.Filter(p)
	writeJSON(w, http.StatusOK, applyLang(exercisesToAny(exercises), p.Lang))
}

// GetExercise godoc
// GET /exercises/{id}
func (h *Handler) GetExercise(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	ex := h.store.GetByID(id)
	if ex == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "exercise not found"})
		return
	}

	lang := r.URL.Query().Get("lang")
	writeJSON(w, http.StatusOK, applyLangSingle(ex, lang))
}

// MetaMuscles godoc
// GET /meta/muscles
func (h *Handler) MetaMuscles(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.store.UniqueMuscles())
}

// MetaLevels godoc
// GET /meta/levels
func (h *Handler) MetaLevels(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.store.UniqueLevels())
}

// MetaCategories godoc
// GET /meta/categories
func (h *Handler) MetaCategories(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.store.UniqueCategories())
}

// MetaEquipment godoc
// GET /meta/equipment
func (h *Handler) MetaEquipment(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.store.UniqueEquipment())
}

// ---- helpers ----

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// exercisesToAny converts a slice of *Exercise to []any for generic lang processing.
func exercisesToAny(exercises []*models.Exercise) []any {
	result := make([]any, len(exercises))
	for i, ex := range exercises {
		result[i] = ex
	}
	return result
}

// applyLang strips or replaces fields based on the lang param for a list.
func applyLang(items []any, lang string) any {
	if lang == "" {
		return items
	}
	result := make([]any, len(items))
	for i, item := range items {
		if ex, ok := item.(*models.Exercise); ok {
			result[i] = applyLangSingle(ex, lang)
		} else {
			result[i] = item
		}
	}
	return result
}

// applyLangSingle returns a map with fields adjusted per lang param.
// lang="ru" → replace name/instructions with ru variants, remove *_ru fields
// lang="en" → strip *_ru fields entirely
// lang=""   → return both (original struct)
func applyLangSingle(ex *models.Exercise, lang string) any {
	if lang == "" {
		return ex
	}

	// Build a generic map so we can selectively include fields.
	m := map[string]any{
		"id":               ex.ID,
		"force":            ex.Force,
		"level":            ex.Level,
		"mechanic":         ex.Mechanic,
		"equipment":        ex.Equipment,
		"primaryMuscles":   ex.PrimaryMuscles,
		"secondaryMuscles": ex.SecondaryMuscles,
		"category":         ex.Category,
		"images":           ex.Images,
	}

	switch lang {
	case "ru":
		if ex.NameRu != "" {
			m["name"] = ex.NameRu
		} else {
			m["name"] = ex.Name
		}
		if ex.InstructionsRu != nil {
			m["instructions"] = ex.InstructionsRu
		} else {
			m["instructions"] = ex.Instructions
		}
	default: // "en" or anything else → English only
		m["name"] = ex.Name
		m["instructions"] = ex.Instructions
	}

	return m
}
