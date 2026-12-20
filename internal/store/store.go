package store

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"jike-insight/internal/model"
)

// Store persists credentials, datasets and interaction data under Dir.
// All read/write operations are serialized by a mutex and files are written
// atomically (temp file + rename) so a crash or concurrent write never leaves
// a truncated/partial file in place of the previous good copy.
type Store struct {
	Dir string
	mu  sync.Mutex
}

func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	return &Store{Dir: dir}, nil
}

// writeFileAtomic writes data to path via a temp file + rename, fsyncing
// before the rename so the previous file survives any write failure.
func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err := tmp.Chmod(perm); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

func (s *Store) key() ([]byte, error) {
	path := filepath.Join(s.Dir, "local.key")
	if b, err := os.ReadFile(path); err == nil {
		if len(b) != 32 {
			return nil, fmt.Errorf("本地密钥文件已损坏（长度 %d），请删除 %s 后重新连接", len(b), path)
		}
		return b, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	// Create exclusively: if two goroutines race to create the first key, one
	// wins and the loser re-reads the winner's key instead of overwriting it.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			if b, err2 := os.ReadFile(path); err2 == nil && len(b) == 32 {
				return b, nil
			}
		}
		return nil, err
	}
	if _, err := f.Write(key); err != nil {
		f.Close()
		return nil, err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	return key, nil
}

func (s *Store) SaveTokens(tokens model.TokenPair) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writeEncrypted("credentials.bin", tokens, nil)
}

func (s *Store) writeEncrypted(name string, value any, aad []byte) error {
	key, err := s.key()
	if err != nil {
		return err
	}
	plain, err := json.Marshal(value)
	if err != nil {
		return err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return err
	}
	sealed := gcm.Seal(nonce, nonce, plain, aad)
	return writeFileAtomic(filepath.Join(s.Dir, name), sealed, 0600)
}

func (s *Store) LoadTokens() (model.TokenPair, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out model.TokenPair
	err := s.readEncrypted("credentials.bin", &out, nil)
	return out, err
}

func (s *Store) readEncrypted(name string, out any, aad []byte) error {
	data, err := os.ReadFile(filepath.Join(s.Dir, name))
	if err != nil {
		return err
	}
	key, err := s.key()
	if err != nil {
		return err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	if len(data) < gcm.NonceSize() {
		return errors.New("invalid credentials")
	}
	plain, err := gcm.Open(nil, data[:gcm.NonceSize()], data[gcm.NonceSize():], aad)
	if err != nil {
		return err
	}
	return json.Unmarshal(plain, out)
}

// Checkpoints are local only. Bind ciphertext to the account/post fingerprint.
func (s *Store) SaveProgress(id [32]byte, rows []model.Received) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(filepath.Join(s.Dir, "interaction-progress"), 0700); err != nil {
		return err
	}
	return s.writeEncrypted(fmt.Sprintf("interaction-progress/%x.bin", id), rows, id[:])
}

func (s *Store) LoadProgress(id [32]byte) ([]model.Received, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var rows []model.Received
	err := s.readEncrypted(fmt.Sprintf("interaction-progress/%x.bin", id), &rows, id[:])
	return rows, err
}

func (s *Store) ClearProgress(ids [][32]byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range ids {
		if err := os.Remove(filepath.Join(s.Dir, fmt.Sprintf("interaction-progress/%x.bin", id))); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

func (s *Store) DeleteTokens() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := os.Remove(filepath.Join(s.Dir, "credentials.bin"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (s *Store) SaveDataset(data model.Dataset) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(filepath.Join(s.Dir, "dataset.json"), b, 0600)
}

// SaveImportedDataset keeps the exact previous file before replacing it. If the
// rollback copy cannot be saved, leave the active dataset untouched.
func (s *Store) SaveImportedDataset(data model.Dataset) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(s.Dir, "dataset.json")
	previous, err := os.ReadFile(path)
	if err == nil {
		if err = writeFileAtomic(filepath.Join(s.Dir, "dataset.previous.json"), previous, 0600); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return writeFileAtomic(path, b, 0600)
}

func (s *Store) LoadPreviousDataset() (model.Dataset, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var data model.Dataset
	b, err := os.ReadFile(filepath.Join(s.Dir, "dataset.previous.json"))
	if err == nil {
		err = json.Unmarshal(b, &data)
	}
	return data, err
}

func (s *Store) LoadDataset() (model.Dataset, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out model.Dataset
	b, err := os.ReadFile(filepath.Join(s.Dir, "dataset.json"))
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(b, &out)
	return out, err
}

func (s *Store) HasTokens() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := os.Stat(filepath.Join(s.Dir, "credentials.bin"))
	return err == nil
}

func (s *Store) HasPreviousBackup() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := os.Stat(filepath.Join(s.Dir, "dataset.previous.json"))
	return err == nil
}

func (s *Store) HasDataset() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := os.Stat(filepath.Join(s.Dir, "dataset.json"))
	return err == nil
}

func (s *Store) DeleteAll() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.RemoveAll(filepath.Join(s.Dir, "interaction-progress")); err != nil {
		return err
	}
	for _, name := range []string{"credentials.bin", "rankings.json", "dataset.json", "dataset.previous.json", "publication.json", "snapshot.json", "local.key"} {
		if err := os.Remove(filepath.Join(s.Dir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

// The leaderboard cache contains only the three displayed names and counts.
func (s *Store) LoadRankings() (map[string]json.RawMessage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data := map[string]json.RawMessage{}
	b, err := os.ReadFile(filepath.Join(s.Dir, "rankings.json"))
	if errors.Is(err, os.ErrNotExist) {
		return data, nil
	}
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(b, &data)
	return data, err
}
func (s *Store) SaveRankings(data map[string]json.RawMessage) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return writeFileAtomic(filepath.Join(s.Dir, "rankings.json"), b, 0600)
}
