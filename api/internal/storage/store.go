package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yuhonas/free-exercise-db-ru/api/internal/models"
)

// Store holds all exercises in memory.
type Store struct {
	exercises []*models.Exercise
	index     map[string]*models.Exercise // keyed by ID
}

// Load reads all .json files from dir and returns a populated Store.
func Load(dir string) (*Store, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read exercises dir %q: %w", dir, err)
	}

	s := &Store{
		index: make(map[string]*models.Exercise),
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read file %q: %w", path, err)
		}

		var ex models.Exercise
		if err := json.Unmarshal(data, &ex); err != nil {
			return nil, fmt.Errorf("parse file %q: %w", path, err)
		}

		s.exercises = append(s.exercises, &ex)
		s.index[ex.ID] = &ex
	}

	return s, nil
}

// Count returns the total number of loaded exercises.
func (s *Store) Count() int {
	return len(s.exercises)
}

// GetByID returns an exercise by its ID, or nil if not found.
func (s *Store) GetByID(id string) *models.Exercise {
	return s.index[id]
}

// Filter returns exercises matching the given params.
func (s *Store) Filter(p models.FilterParams) []*models.Exercise {
	var result []*models.Exercise

	muscle := strings.ToLower(p.Muscle)
	search := strings.ToLower(p.Search)

	for _, ex := range s.exercises {
		if p.Level != "" && !strings.EqualFold(ex.Level, p.Level) {
			continue
		}
		if p.Category != "" && !strings.EqualFold(ex.Category, p.Category) {
			continue
		}
		if p.Equipment != "" {
			if ex.Equipment == nil || !strings.EqualFold(*ex.Equipment, p.Equipment) {
				continue
			}
		}
		if muscle != "" && !hasMuscle(ex.PrimaryMuscles, muscle) {
			continue
		}
		if search != "" {
			nameMatch := strings.Contains(strings.ToLower(ex.Name), search)
			nameRuMatch := strings.Contains(strings.ToLower(ex.NameRu), search)
			if !nameMatch && !nameRuMatch {
				continue
			}
		}
		result = append(result, ex)
	}
	return result
}

func hasMuscle(muscles []string, query string) bool {
	for _, m := range muscles {
		if strings.Contains(strings.ToLower(m), query) {
			return true
		}
	}
	return false
}

// UniqueMuscles returns all distinct primaryMuscles values (sorted).
func (s *Store) UniqueMuscles() []string {
	return s.collectUnique(func(ex *models.Exercise) []string { return ex.PrimaryMuscles })
}

// UniqueLevels returns all distinct level values (sorted).
func (s *Store) UniqueLevels() []string {
	return s.collectUnique(func(ex *models.Exercise) []string {
		if ex.Level == "" {
			return nil
		}
		return []string{ex.Level}
	})
}

// UniqueCategories returns all distinct category values (sorted).
func (s *Store) UniqueCategories() []string {
	return s.collectUnique(func(ex *models.Exercise) []string {
		if ex.Category == "" {
			return nil
		}
		return []string{ex.Category}
	})
}

// UniqueEquipment returns all distinct equipment values (sorted).
func (s *Store) UniqueEquipment() []string {
	return s.collectUnique(func(ex *models.Exercise) []string {
		if ex.Equipment == nil {
			return nil
		}
		return []string{*ex.Equipment}
	})
}

func (s *Store) collectUnique(fn func(*models.Exercise) []string) []string {
	seen := make(map[string]struct{})
	var result []string
	for _, ex := range s.exercises {
		for _, v := range fn(ex) {
			if v == "" {
				continue
			}
			if _, ok := seen[v]; !ok {
				seen[v] = struct{}{}
				result = append(result, v)
			}
		}
	}
	sort.Strings(result)
	return result
}
