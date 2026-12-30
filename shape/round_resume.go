package shape

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/KogenAI/kogen-coordinator/durable"
	"github.com/KogenAI/kogen-coordinator/project"
)

const roundCheckpointFile = "round-checkpoint.json"

type roundCheckpoint struct {
	Version     int               `json:"version"`
	RequestHash string            `json:"request_hash"`
	BaseHead    string            `json:"base_head"`
	Round       int               `json:"round"`
	Files       map[string]string `json:"files"`
	Feedback    string            `json:"feedback"`
	Answers     []map[string]any  `json:"answers,omitempty"`
}

type roundResume struct {
	round     int
	baseHead  string
	newBase   string
	baseMoved bool
	files     map[string]string
	feedback  string
	answers   []map[string]any
}

func shortCommit(head string) string {
	if len(head) > 12 {
		return head[:12]
	}
	return head
}

func (sh *shaping) saveRoundCheckpoint(round int, feedback string, answers []map[string]any) error {
	if round <= 0 {
		return nil
	}
	roundDir := filepath.Join(sh.stateDir, "shape-rounds", strconv.Itoa(round))
	files := make(map[string]string, len(sh.proposed))
	for _, p := range sortedKeys(sh.proposed) {
		if !normalPath(p) {
			continue
		}
		data := []byte(sh.proposed[p])
		dest := filepath.Join(roundDir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, data, 0o644); err != nil {
			return err
		}
		files[p] = ContentHash(data)
	}
	cp := roundCheckpoint{
		Version:     1,
		RequestHash: ContentHash([]byte(sh.request)),
		BaseHead:    sh.repo.Head(),
		Round:       round,
		Files:       files,
		Feedback:    feedback,
		Answers:     cloneAnswerRounds(answers),
	}
	b, err := project.EncodeJSON(cp)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(sh.stateDir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(sh.stateDir, roundCheckpointFile+".*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, err = f.Write(b)
	if err == nil {
		err = f.Chmod(0o600)
	}
	if err == nil {
		err = durable.Sync(f)
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp, filepath.Join(sh.stateDir, roundCheckpointFile))
	}
	if err != nil {
		os.Remove(tmp)
	}
	return err
}

func removeRoundCheckpoint(stateDir string) {
	_ = os.Remove(filepath.Join(stateDir, roundCheckpointFile))
}

func cloneAnswerRounds(rounds []map[string]any) []map[string]any {
	if len(rounds) == 0 {
		return nil
	}
	out := make([]map[string]any, len(rounds))
	for i, r := range rounds {
		raw, err := json.Marshal(r)
		if err != nil {
			continue
		}
		var copied map[string]any
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		if err := dec.Decode(&copied); err != nil {
			continue
		}
		out[i] = copied
	}
	return out
}

func loadRoundResume(stateDir, root, slug, request, currentHead string) (*roundResume, string) {
	path := filepath.Join(stateDir, roundCheckpointFile)
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ""
	}
	if err != nil || !info.Mode().IsRegular() {
		removeRoundCheckpoint(stateDir)
		return nil, "saved round checkpoint is unreadable"
	}
	b, err := os.ReadFile(path)
	if err != nil {
		removeRoundCheckpoint(stateDir)
		return nil, "saved round checkpoint is unreadable"
	}
	var cp roundCheckpoint
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	if err := dec.Decode(&cp); err != nil {
		removeRoundCheckpoint(stateDir)
		return nil, "saved round checkpoint is damaged"
	}
	if err := dec.Decode(new(any)); !errors.Is(err, io.EOF) {
		removeRoundCheckpoint(stateDir)
		return nil, "saved round checkpoint is damaged"
	}
	if cp.Version != 1 || cp.Round <= 0 || strings.TrimSpace(cp.RequestHash) == "" || strings.TrimSpace(cp.BaseHead) == "" {
		removeRoundCheckpoint(stateDir)
		return nil, "saved round checkpoint is incomplete or damaged"
	}
	if cp.RequestHash != ContentHash([]byte(request)) {
		removeRoundCheckpoint(stateDir)
		return nil, fmt.Sprintf("saved round %d belongs to a different request", cp.Round)
	}
	files := make(map[string]string, len(cp.Files))
	if len(cp.Files) > 0 {
		prefix := ".kogen/local/shaping/" + slug + "/shape-rounds/" + strconv.Itoa(cp.Round) + "/"
		for _, p := range sortedKeys(cp.Files) {
			if !normalPath(p) {
				removeRoundCheckpoint(stateDir)
				return nil, fmt.Sprintf("saved round %d contains an invalid file path %s", cp.Round, p)
			}
			data, ok := custodyBytes(root, prefix+p)
			if !ok {
				removeRoundCheckpoint(stateDir)
				return nil, fmt.Sprintf("saved round %d file %s is missing or damaged", cp.Round, p)
			}
			if ContentHash(data) != cp.Files[p] {
				removeRoundCheckpoint(stateDir)
				return nil, fmt.Sprintf("saved round %d file %s is damaged", cp.Round, p)
			}
			files[p] = string(data)
		}
	}
	return &roundResume{
		round:     cp.Round,
		baseHead:  cp.BaseHead,
		newBase:   currentHead,
		baseMoved: cp.BaseHead != currentHead,
		files:     files,
		feedback:  cp.Feedback,
		answers:   cp.Answers,
	}, ""
}
