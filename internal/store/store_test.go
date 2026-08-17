package store

import (
	"path/filepath"
	"testing"

	"portkeeper/internal/model"
)

func TestStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	err = st.Update(func(cfg *model.Config) error {
		cfg.Servers = append(cfg.Servers, model.Server{ID: "s1", Name: "a", Host: "1.2.3.4", Port: 22})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	st2, err := Open(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := st2.Get()
	if len(cfg.Servers) != 1 || cfg.Servers[0].Host != "1.2.3.4" {
		t.Fatalf("%+v", cfg.Servers)
	}
}
