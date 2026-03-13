package storage

import (
	"crypto/rand"
	"encoding/hex"
	"sync"

	"github.com/amazinum/test_task_doit/internal/models"
)

func NewID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

type Store struct {
	mu       sync.RWMutex
	sessions []*models.Session
	index    map[string]*models.Session
}

func NewStore() *Store {
	return &Store{
		sessions: []*models.Session{},
		index:    make(map[string]*models.Session),
	}
}

func (s *Store) Save(session *models.Session) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions = append(s.sessions, session)
	s.index[session.ID] = session
}

func (s *Store) GetAll() []*models.Session {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*models.Session, len(s.sessions))
	copy(result, s.sessions)
	return result
}

func (s *Store) GetByID(id string) (*models.Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sess, ok := s.index[id]
	return sess, ok
}
