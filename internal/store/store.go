package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"portkeeper/internal/model"
)

type Store struct {
	mu   sync.Mutex
	path string
	cfg  model.Config
}

func DefaultDir() (string, error) {
	if runtime.GOOS == "windows" {
		base := os.Getenv("AppData")
		if base == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			base = filepath.Join(home, "AppData", "Roaming")
		}
		return filepath.Join(base, "PortKeeper"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "portkeeper"), nil
}

func LogDir() (string, error) {
	if runtime.GOOS == "windows" {
		dir, err := DefaultDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(dir, "logs"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "portkeeper", "logs"), nil
}

func Open(path string) (*Store, error) {
	if path == "" {
		dir, err := DefaultDir()
		if err != nil {
			return nil, err
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
		path = filepath.Join(dir, "config.json")
	} else {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, err
		}
	}
	s := &Store{path: path, cfg: model.DefaultConfig()}
	if err := s.load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return s, nil
}

func (s *Store) Path() string { return s.path }

func (s *Store) load() error {
	b, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	var cfg model.Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		return err
	}
	if cfg.Version == 0 {
		cfg.Version = 1
	}
	if cfg.Settings.DefaultBind == "" {
		cfg.Settings = model.DefaultSettings()
	}
	if cfg.Groups == nil {
		cfg.Groups = []model.Group{}
	}
	if cfg.Servers == nil {
		cfg.Servers = []model.Server{}
	}
	if cfg.Tunnels == nil {
		cfg.Tunnels = []model.Tunnel{}
	}
	if cfg.Scenes == nil {
		cfg.Scenes = []model.Scene{}
	}
	s.cfg = cfg
	return nil
}

func (s *Store) save() error {
	b, err := json.MarshalIndent(s.cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) Get() model.Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneConfig(s.cfg)
}

func (s *Store) Update(fn func(cfg *model.Config) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := fn(&s.cfg); err != nil {
		return err
	}
	return s.save()
}

func cloneConfig(c model.Config) model.Config {
	out := c
	out.Groups = append([]model.Group{}, c.Groups...)
	out.Servers = append([]model.Server{}, c.Servers...)
	out.Tunnels = append([]model.Tunnel{}, c.Tunnels...)
	out.Scenes = append([]model.Scene{}, c.Scenes...)
	out.LastRunning = append([]string{}, c.LastRunning...)
	return out
}
