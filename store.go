package main

import (
	"sort"
	"sync"
)

// Note is a single text note.
type Note struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

// Store keeps notes in memory. It is safe for concurrent use.
type Store struct {
	mu     sync.Mutex
	nextID int
	notes  map[int]Note
}

// NewStore returns an empty store. IDs start at 1.
func NewStore() *Store {
	return &Store{nextID: 1, notes: make(map[int]Note)}
}

// Create adds a note and returns it with its new ID.
func (s *Store) Create(text string) Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := Note{ID: s.nextID, Text: text}
	s.notes[n.ID] = n
	s.nextID++
	return n
}

// Get returns the note with the given ID, and whether it exists.
func (s *Store) Get(id int) (Note, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n, ok := s.notes[id]
	return n, ok
}

// List returns all notes, ordered by ID.
func (s *Store) List() []Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Note, 0, len(s.notes))
	for _, n := range s.notes {
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Delete removes a note. It reports whether the note existed.
func (s *Store) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.notes[id]; !ok {
		return false
	}
	delete(s.notes, id)
	return true
}
