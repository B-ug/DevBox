package clipboard

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
)

const fileName = "clipboard.history"

// ErrLocked means a history file is there and cannot be opened. Callers
// keep the file until the user chooses to replace it.
var ErrLocked = errors.New("clipboard: history cannot be opened")

// Codec seals and opens the history file. Protect and Open must both be set.
type Codec struct {
	Protect func([]byte) ([]byte, error)
	Open    func([]byte) ([]byte, error)
}

// Load reads the history in dir. A missing file is an empty history.
// A file that cannot be opened returns ErrLocked and leaves the file in place.
func Load(dir string) (History, error) {
	return LoadWith(dir, DefaultCodec())
}

// LoadWith reads the history with codec.
func LoadWith(dir string, codec Codec) (History, error) {
	if dir == "" {
		return History{}, nil
	}
	b, err := os.ReadFile(filepath.Join(dir, fileName))
	if errors.Is(err, os.ErrNotExist) {
		return History{}, nil
	}
	if err != nil {
		return History{}, ErrLocked
	}
	if codec.Open == nil {
		return History{}, ErrLocked
	}
	plain, err := codec.Open(b)
	if err != nil {
		return History{}, ErrLocked
	}
	var h History
	if err := json.Unmarshal(plain, &h); err != nil {
		return History{}, ErrLocked
	}
	h.repair()
	return h, nil
}

// Save writes the history in dir. An empty dir skips the write.
func Save(dir string, h History) error {
	return SaveWith(dir, h, DefaultCodec())
}

// SaveWith writes the history with codec.
func SaveWith(dir string, h History, codec Codec) error {
	if dir == "" {
		return nil
	}
	if codec.Protect == nil {
		return errors.New("clipboard: missing sealer")
	}
	plain, err := json.Marshal(h)
	if err != nil {
		return err
	}
	sealed, err := codec.Protect(plain)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return writeAtomic(filepath.Join(dir, fileName), sealed)
}

func (h *History) repair() {
	maxID := 0
	kept := h.Records[:0]
	for _, rec := range h.Records {
		switch rec.Kind {
		case KindText, KindImage, KindFile:
		default:
			continue
		}
		if n, err := strconv.Atoi(rec.ID); err == nil && n > maxID {
			maxID = n
		}
		kept = append(kept, rec)
	}
	h.Records = kept
	if h.NextID <= maxID {
		h.NextID = maxID + 1
	}
}

func writeAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(path)
		if err2 := os.Rename(tmp, path); err2 != nil {
			_ = os.Remove(tmp)
			return err2
		}
	}
	return nil
}
