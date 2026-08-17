package secret

import (
	"errors"
	"sync"

	"github.com/zalando/go-keyring"
)

var ErrNotFound = errors.New("secret not found")

type Store interface {
	Set(key, value string) error
	Get(key string) (string, error)
	Delete(key string) error
}

const serviceName = "PortKeeper"

type KeyringStore struct{}

func NewKeyring() *KeyringStore { return &KeyringStore{} }

func (k *KeyringStore) Set(key, value string) error {
	return keyring.Set(serviceName, key, value)
}

func (k *KeyringStore) Get(key string) (string, error) {
	v, err := keyring.Get(serviceName, key)
	if err != nil {
		if errors.Is(err, keyring.ErrNotFound) {
			return "", ErrNotFound
		}
		return "", err
	}
	return v, nil
}

func (k *KeyringStore) Delete(key string) error {
	err := keyring.Delete(serviceName, key)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}

type MemoryStore struct {
	mu sync.Mutex
	m  map[string]string
}

func NewMemory() *MemoryStore {
	return &MemoryStore{m: map[string]string{}}
}

func (s *MemoryStore) Set(key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key] = value
	return nil
}

func (s *MemoryStore) Get(key string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.m[key]
	if !ok {
		return "", ErrNotFound
	}
	return v, nil
}

func (s *MemoryStore) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, key)
	return nil
}
