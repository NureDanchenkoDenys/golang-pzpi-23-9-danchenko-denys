package session

import (
	"context"
	"crypto/rand"
	"net/http"
	"sync"
	"time"
)

const lifetime = 8 * time.Hour

type State struct {
	mu                            sync.Mutex
	id                            string
	expires                       time.Time
	CSRF, CheckoutToken, Flash    string
	Admin                         bool
	Cart                          map[uint64]int
	Orders                        map[uint64]bool
	LastOrder                     uint64
	CompletedToken                string
	PaymentOrder                  uint64
	PaymentData, PaymentSignature string
}
type Store struct {
	mu       sync.Mutex
	sessions map[string]*State
	secure   bool
}

func New(ctx context.Context, secure bool) *Store {
	s := &Store{sessions: make(map[string]*State), secure: secure}
	go func() {
		timer := time.NewTicker(10 * time.Minute)
		defer timer.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-timer.C:
				s.mu.Lock()
				for id, entry := range s.sessions {
					if !entry.expires.After(now) {
						delete(s.sessions, id)
					}
				}
				s.mu.Unlock()
			}
		}
	}()
	return s
}
func (s *Store) cookie(w http.ResponseWriter, st *State) {
	http.SetCookie(w, &http.Cookie{Name: "bookshop", Value: st.id, Path: "/", Expires: st.expires, MaxAge: int(lifetime.Seconds()), HttpOnly: true, Secure: s.secure, SameSite: http.SameSiteLaxMode})
}

func (s *Store) Acquire(w http.ResponseWriter, r *http.Request) (*State, func()) {
	var id string
	if c, e := r.Cookie("bookshop"); e == nil {
		id = c.Value
	}
	s.mu.Lock()
	st := s.sessions[id]
	s.mu.Unlock()
	if st != nil {
		st.mu.Lock()
		s.mu.Lock()
		valid := s.sessions[id] == st && time.Now().Before(st.expires)
		s.mu.Unlock()
		if valid {
			return st, st.mu.Unlock
		}
		st.mu.Unlock()
	}
	st = &State{id: rand.Text(), expires: time.Now().Add(lifetime), CSRF: rand.Text(), CheckoutToken: rand.Text(), Cart: make(map[uint64]int), Orders: make(map[uint64]bool)}
	st.mu.Lock()
	s.mu.Lock()
	s.sessions[st.id] = st
	s.mu.Unlock()
	s.cookie(w, st)
	return st, st.mu.Unlock
}

func (s *Store) Rotate(w http.ResponseWriter, st *State) {
	s.mu.Lock()
	delete(s.sessions, st.id)
	st.id = rand.Text()
	st.expires = time.Now().Add(lifetime)
	st.CSRF = rand.Text()
	s.sessions[st.id] = st
	s.mu.Unlock()
	s.cookie(w, st)
}
