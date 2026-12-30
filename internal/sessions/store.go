package sessions

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

const (
	maxCachedParsedSessions = 64
	maxSessionPathIndex     = 1024
)

type cachedFileEntry struct {
	modTimeNano int64
	sizeBytes   int64
	parsed      *ParsedSession
}

type Store struct {
	mu          sync.RWMutex
	cache       map[string]cachedFileEntry
	order       []string
	idPathIndex map[string]string
}

func NewStore() *Store {
	return &Store{
		cache:       map[string]cachedFileEntry{},
		idPathIndex: map[string]string{},
	}
}

func (store *Store) ScanAll(homePath string) ([]*ParsedSession, WorkspaceIndex) {
	workspaceIndex := ReadWorkspaceIndex(homePath)
	logFiles := discoverSessionLogFiles(homePath)
	results := make([]*ParsedSession, 0, len(logFiles))
	seenIDs := map[string]bool{}

	for _, filePath := range logFiles {
		parsed, err := store.loadCached(filePath)
		if err != nil || parsed == nil || parsed.Summary.ID == "" {
			continue
		}
		if seenIDs[parsed.Summary.ID] {
			continue
		}
		seenIDs[parsed.Summary.ID] = true
		store.rememberSessionPath(homePath, parsed.Summary.ID, filePath)
		results = append(results, parsed)
	}
	return results, workspaceIndex
}

func (store *Store) ListSessions(homePath string, filter ListFilter) (ListResult, error) {
	allParsed, workspaceIndex := store.ScanAll(homePath)
	filtered := make([]SessionSummary, 0, len(allParsed))
	normalizedCwd := normalizePathCompare(filter.Cwd)
	searchNeedle := strings.ToLower(strings.TrimSpace(filter.Search))

	for _, parsed := range allParsed {
		if isSubagentSession(parsed.Summary) {
			continue
		}
		summary := mergeWorkspaceMetadata(parsed.Summary, workspaceIndex)
		if summary.Archived != filter.Archived {
			continue
		}
		if normalizedCwd != "" && normalizePathCompare(summary.Cwd) != normalizedCwd {
			continue
		}
		if searchNeedle != "" && !matchesSearch(summary, searchNeedle) {
			continue
		}
		filtered = append(filtered, summary)
	}

	sort.Slice(filtered, func(leftIdx int, rightIdx int) bool {
		left := filtered[leftIdx]
		right := filtered[rightIdx]
		if left.Pinned != right.Pinned {
			return left.Pinned
		}
		if left.Pinned && right.Pinned {
			leftRank, leftOK := workspaceIndex.PinnedOrder[left.ID]
			rightRank, rightOK := workspaceIndex.PinnedOrder[right.ID]
			if leftOK && rightOK && leftRank != rightRank {
				return leftRank < rightRank
			}
		}
		if left.UpdatedAt != right.UpdatedAt {
			return left.UpdatedAt > right.UpdatedAt
		}
		return left.ID < right.ID
	})

	limit := filter.Limit
	if limit <= 0 {
		limit = 30
	}
	if limit > 100 {
		limit = 100
	}
	offset := parseOffsetCursor(filter.Cursor)
	total := len(filtered)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	page := make([]SessionSummary, end-offset)
	copy(page, filtered[offset:end])

	nextCursor := ""
	if end < total {
		nextCursor = "offset:" + strconv.Itoa(end)
	}
	workspaces := make([]WorkspaceRecord, len(workspaceIndex.Workspaces))
	copy(workspaces, workspaceIndex.Workspaces)

	return ListResult{
		Sessions:   page,
		Workspaces: workspaces,
		NextCursor: nextCursor,
		Total:      total,
	}, nil
}

func (store *Store) ReadSession(homePath string, sessionID string, turnOffset int, limit int) (SessionDetail, error) {
	targetID := strings.TrimSpace(sessionID)
	if targetID == "" {
		return SessionDetail{}, ErrSessionNotFound
	}
	workspaceIndex := ReadWorkspaceIndex(homePath)
	matched, err := store.resolveSessionByID(homePath, targetID)
	if err != nil || matched == nil {
		return SessionDetail{}, ErrSessionNotFound
	}
	summary := mergeWorkspaceMetadata(matched.Summary, workspaceIndex)
	totalTurns := len(matched.Turns)
	if turnOffset < 0 {
		turnOffset = 0
	}
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	end := totalTurns - turnOffset
	if end < 0 {
		end = 0
	}
	start := end - limit
	if start < 0 {
		start = 0
	}
	turns := cloneTurns(matched.Turns[start:end])
	return SessionDetail{
		Summary:    summary,
		Turns:      turns,
		TotalTurns: totalTurns,
		HasMore:    start > 0,
	}, nil
}

func (store *Store) LookupSummary(homePath string, sessionID string) (SessionSummary, error) {
	detail, err := store.ReadSession(homePath, sessionID, 0, 1)
	if err != nil {
		return SessionSummary{}, err
	}
	return detail.Summary, nil
}

func (store *Store) resolveSessionByID(homePath string, targetID string) (*ParsedSession, error) {
	// Fast path 1: Previously indexed path for this home+sessionID.
	if indexedPath, ok := store.lookupSessionPath(homePath, targetID); ok {
		if parsed, err := store.loadCached(indexedPath); err == nil && parsed != nil && parsed.Summary.ID == targetID {
			return parsed, nil
		}
		store.forgetSessionPath(homePath, targetID)
	}

	// Fast path 2: Direct directory match (sessions/<project>/<sessionID>/session.*.jsonl* or sessions/<sessionID>/...).
	logFiles := discoverSessionLogFiles(homePath)
	for _, filePath := range logFiles {
		if filepath.Base(filepath.Dir(filePath)) == targetID {
			if parsed, err := store.loadCached(filePath); err == nil && parsed != nil && parsed.Summary.ID == targetID {
				store.rememberSessionPath(homePath, targetID, filePath)
				return parsed, nil
			}
		}
	}

	// Fallback: Check remaining session logs by reading only their header ID before full parse.
	for _, filePath := range logFiles {
		if filepath.Base(filepath.Dir(filePath)) == targetID {
			continue
		}
		headerID, err := peekSessionHeaderID(filePath)
		if err != nil || headerID != targetID {
			continue
		}
		if parsed, err := store.loadCached(filePath); err == nil && parsed != nil && parsed.Summary.ID == targetID {
			store.rememberSessionPath(homePath, targetID, filePath)
			return parsed, nil
		}
	}

	return nil, ErrSessionNotFound
}

func sessionPathIndexKey(homePath string, sessionID string) string {
	return homePath + "\x00" + sessionID
}

func (store *Store) lookupSessionPath(homePath string, sessionID string) (string, bool) {
	store.mu.RLock()
	path, ok := store.idPathIndex[sessionPathIndexKey(homePath, sessionID)]
	store.mu.RUnlock()
	return path, ok
}

func (store *Store) rememberSessionPath(homePath string, sessionID string, filePath string) {
	key := sessionPathIndexKey(homePath, sessionID)
	store.mu.Lock()
	if len(store.idPathIndex) >= maxSessionPathIndex {
		if _, exists := store.idPathIndex[key]; !exists {
			store.idPathIndex = map[string]string{}
		}
	}
	store.idPathIndex[key] = filePath
	store.mu.Unlock()
}

func (store *Store) forgetSessionPath(homePath string, sessionID string) {
	store.mu.Lock()
	delete(store.idPathIndex, sessionPathIndexKey(homePath, sessionID))
	store.mu.Unlock()
}

func (store *Store) removeCacheKeyLocked(filePath string) {
	delete(store.cache, filePath)
	for i, existing := range store.order {
		if existing == filePath {
			copy(store.order[i:], store.order[i+1:])
			store.order[len(store.order)-1] = ""
			store.order = store.order[:len(store.order)-1]
			return
		}
	}
}

func (store *Store) touchCacheOrderLocked(filePath string) {
	if len(store.order) > 0 && store.order[len(store.order)-1] == filePath {
		return
	}
	for i, existing := range store.order {
		if existing == filePath {
			copy(store.order[i:], store.order[i+1:])
			store.order[len(store.order)-1] = filePath
			return
		}
	}
	store.order = append(store.order, filePath)
}

func (store *Store) loadCached(filePath string) (*ParsedSession, error) {
	info, err := os.Stat(filePath)
	if err != nil || info.IsDir() {
		return nil, err
	}
	modNano := info.ModTime().UnixNano()
	sizeBytes := info.Size()

	store.mu.Lock()
	cached, exists := store.cache[filePath]
	if exists && cached.modTimeNano == modNano && cached.sizeBytes == sizeBytes {
		store.touchCacheOrderLocked(filePath)
		store.mu.Unlock()
		return cached.parsed, nil
	}
	store.mu.Unlock()

	parsed, parseErr := ParseSessionFile(filePath, info.ModTime().UnixMilli())
	if parseErr != nil {
		return nil, parseErr
	}
	store.mu.Lock()
	store.removeCacheKeyLocked(filePath)
	for len(store.order) >= maxCachedParsedSessions {
		evict := store.order[0]
		copy(store.order, store.order[1:])
		store.order[len(store.order)-1] = ""
		store.order = store.order[:len(store.order)-1]
		delete(store.cache, evict)
	}
	store.order = append(store.order, filePath)
	store.cache[filePath] = cachedFileEntry{
		modTimeNano: modNano,
		sizeBytes:   sizeBytes,
		parsed:      parsed,
	}
	store.mu.Unlock()
	return parsed, nil
}
