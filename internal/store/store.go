package store

import (
    "encoding/json"
    "os"
    "sync"
    "openclaw-gui/internal/config"
)

type Store struct {
    mu    sync.RWMutex
    file  string
    data  map[string]interface{}
}

func New(cfg *config.Config) *Store {
    s := &Store{file: cfg.DataDir + "/store.json", data: make(map[string]interface{})}
    s.load()
    return s
}

func (s *Store) load() {
    s.mu.Lock()
    defer s.mu.Unlock()
    if f, err := os.ReadFile(s.file); err == nil {
        json.Unmarshal(f, &s.data)
    }
}

func (s *Store) Save() error {
    s.mu.Lock()
    defer s.mu.Unlock()
    os.MkdirAll(s.file[:len(s.file)-len("store.json")], 0755)
    b, _ := json.MarshalIndent(s.data, "", "  ")
    return os.WriteFile(s.file, b, 0644)
}

func (s *Store) Get(key string) (interface{}, bool) { s.mu.RLock(); defer s.mu.RUnlock(); v, ok := s.data[key]; return v, ok }
func (s *Store) Set(key string, value interface{}) { s.mu.Lock(); s.data[key] = value; s.mu.Unlock() }
