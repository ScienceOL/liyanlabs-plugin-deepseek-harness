package sessions

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/klauspost/compress/zstd"
)

var ErrSessionNotFound = errors.New("session not found")

var sessionLogPriority = []string{
	"session.v4.jsonl.zstd",
	"session.v4.jsonl",
	"session.v3.jsonl.zstd",
	"session.v3.jsonl",
	"session.v2.jsonl.zstd",
	"session.v2.jsonl",
	"session.v1.jsonl.zstd",
	"session.v1.jsonl",
	"session.jsonl.zstd",
	"session.jsonl",
}

type TokenUsage struct {
	InputTokens      int64
	OutputTokens     int64
	CacheReadTokens  int64
	CacheWriteTokens int64
	ReasoningTokens  int64
	TotalTokens      int64
}

type UsageEvent struct {
	Timestamp        int64
	InputTokens      int64
	OutputTokens     int64
	CacheReadTokens  int64
	CacheWriteTokens int64
	ReasoningTokens  int64
	TotalTokens      int64
}

type Item struct {
	ID        string
	Type      string
	Text      string
	Summary   string
	CallID    string
	ToolName  string
	Arguments string
	Output    string
	IsError   bool
	Status    string
}

type Turn struct {
	ID          string
	Index       int
	TurnNumber  int
	Status      string
	Provider    string
	Model       string
	StartedAt   int64
	CompletedAt int64
	Items       []Item
	Usage       *TokenUsage
}

type ApprovalRecord struct {
	ID       string
	ToolName string
	CallID   string
	Reason   string
	Outcome  string
}

type SessionSummary struct {
	ID               string
	Title            string
	Preview          string
	Cwd              string
	WorkspaceID      string
	Provider         string
	Model            string
	ReasoningEffort  string
	PermissionPreset string
	CreatedAt        int64
	UpdatedAt        int64
	Archived         bool
	Pinned           bool
	TokensUsed       int64
	Status           string
	Origin           string
	ParentSessionID  string
	DelegationDepth  int
	FilePath         string
}

type ParsedSession struct {
	Summary         SessionSummary
	Turns           []Turn
	UsageEvents     []UsageEvent
	ApprovalHistory []ApprovalRecord
}

type ListFilter struct {
	Cursor   string
	Limit    int
	Cwd      string
	Archived bool
	Search   string
}

type ListResult struct {
	Sessions   []SessionSummary
	Workspaces []WorkspaceRecord
	NextCursor string
	Total      int
}

type SessionDetail struct {
	Summary    SessionSummary
	Turns      []Turn
	TotalTurns int
	HasMore    bool
}

type cachedFileEntry struct {
	modTimeNano int64
	sizeBytes   int64
	parsed      *ParsedSession
}

type Store struct {
	mu    sync.RWMutex
	cache map[string]cachedFileEntry
}

func NewStore() *Store {
	return &Store{
		cache: map[string]cachedFileEntry{},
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
	allParsed, workspaceIndex := store.ScanAll(homePath)
	var matched *ParsedSession
	for _, parsed := range allParsed {
		if parsed.Summary.ID == targetID {
			matched = parsed
			break
		}
	}
	if matched == nil {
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

func (store *Store) loadCached(filePath string) (*ParsedSession, error) {
	info, err := os.Stat(filePath)
	if err != nil || info.IsDir() {
		return nil, err
	}
	modNano := info.ModTime().UnixNano()
	sizeBytes := info.Size()

	store.mu.RLock()
	cached, exists := store.cache[filePath]
	store.mu.RUnlock()
	if exists && cached.modTimeNano == modNano && cached.sizeBytes == sizeBytes {
		return cached.parsed, nil
	}

	parsed, parseErr := ParseSessionFile(filePath, info.ModTime().UnixMilli())
	if parseErr != nil {
		return nil, parseErr
	}
	store.mu.Lock()
	store.cache[filePath] = cachedFileEntry{
		modTimeNano: modNano,
		sizeBytes:   sizeBytes,
		parsed:      parsed,
	}
	store.mu.Unlock()
	return parsed, nil
}

func discoverSessionLogFiles(homePath string) []string {
	sessionsRoot := filepath.Join(homePath, "sessions")
	if _, err := os.Stat(sessionsRoot); err != nil {
		return nil
	}
	files := []string{}
	var walkDir func(currentDir string, depth int)
	walkDir = func(currentDir string, depth int) {
		if depth > 3 {
			return
		}
		entries, err := os.ReadDir(currentDir)
		if err != nil {
			return
		}
		entryNames := map[string]bool{}
		subdirs := []string{}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() {
				subdirs = append(subdirs, filepath.Join(currentDir, name))
			} else {
				entryNames[name] = true
			}
		}
		for _, candidate := range sessionLogPriority {
			if entryNames[candidate] {
				files = append(files, filepath.Join(currentDir, candidate))
				return
			}
		}
		for _, subdir := range subdirs {
			walkDir(subdir, depth+1)
		}
	}
	walkDir(sessionsRoot, 0)
	sort.Strings(files)
	return files
}

type headerLineDoc struct {
	Type            string `json:"type"`
	Version         int    `json:"version"`
	ID              string `json:"id"`
	CreatedAt       int64  `json:"createdAt"`
	IsSeeded        bool   `json:"isSeeded"`
	DelegationDepth int    `json:"delegationDepth"`
	Cwd             string `json:"cwd"`
	ParentSession   string `json:"parentSession"`
	Origin          string `json:"origin"`
	AgentPreset     string `json:"agentPreset"`
}

type sessionEventDoc struct {
	Type            string          `json:"type"`
	Seq             int64           `json:"seq"`
	Time            int64           `json:"time"`
	SurfaceOp       json.RawMessage `json:"surfaceOp"`
	SourceEventSeqs json.RawMessage `json:"sourceEventSeqs"`
	Ignorable       bool            `json:"ignorable"`
	Data            json.RawMessage `json:"data"`
}

type contentBlockDoc struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
	MediaType string          `json:"mediaType"`
}

type messageSourceDoc struct {
	Kind     string `json:"kind"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
}

type userMessageDoc struct {
	ID      string            `json:"id"`
	Role    string            `json:"role"`
	Source  messageSourceDoc  `json:"source"`
	Content []contentBlockDoc `json:"content"`
}

type wrappedUserMessageDoc struct {
	Message *userMessageDoc `json:"message"`
}

type usageDoc struct {
	InputTokens      int64 `json:"inputTokens"`
	OutputTokens     int64 `json:"outputTokens"`
	TotalTokens      int64 `json:"totalTokens"`
	CacheReadTokens  int64 `json:"cacheReadTokens"`
	CacheWriteTokens int64 `json:"cacheWriteTokens"`
	ReasoningTokens  int64 `json:"reasoningTokens"`
}

type assistantMessageDataDoc struct {
	Turn        int  `json:"turn"`
	Step        int  `json:"step"`
	Interrupted bool `json:"interrupted"`
	Message     struct {
		ID      string            `json:"id"`
		Role    string            `json:"role"`
		Source  messageSourceDoc  `json:"source"`
		Content []contentBlockDoc `json:"content"`
	} `json:"message"`
	Usage *usageDoc `json:"usage"`
}

type toolCallDataDoc struct {
	Turn      int             `json:"turn"`
	Step      int             `json:"step"`
	CallID    string          `json:"callId"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type toolResultDataDoc struct {
	Turn    int `json:"turn"`
	Step    int `json:"step"`
	Message struct {
		ID         string            `json:"id"`
		Role       string            `json:"role"`
		ToolCallID string            `json:"toolCallId"`
		Content    []contentBlockDoc `json:"content"`
		IsError    bool              `json:"isError"`
	} `json:"message"`
	Error *struct {
		Name    string `json:"name"`
		Code    string `json:"code"`
		Reason  string `json:"reason"`
		Message string `json:"message"`
	} `json:"error"`
}

type turnStartDataDoc struct {
	Turn int `json:"turn"`
}

type turnEndDataDoc struct {
	Turn   int `json:"turn"`
	Reason struct {
		Kind  string `json:"kind"`
		Error *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	} `json:"reason"`
}

type sessionTitleDataDoc struct {
	Title string `json:"title"`
}

type permissionPresetDataDoc struct {
	Preset string `json:"preset"`
}

type requestHeaderDataDoc struct {
	Header struct {
		Config struct {
			Provider        string `json:"provider"`
			Model           string `json:"model"`
			ReasoningEffort string `json:"reasoningEffort"`
		} `json:"config"`
	} `json:"header"`
}

type requestContextDataDoc struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
}

type approvalAskedDataDoc struct {
	ID       string `json:"id"`
	ToolName string `json:"toolName"`
	CallID   string `json:"callId"`
	Reason   string `json:"reason"`
}

type approvalDecidedDataDoc struct {
	ID      string `json:"id"`
	Outcome string `json:"outcome"`
}

func ParseSessionFile(filePath string, fallbackModTimeMs int64) (*ParsedSession, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var stream io.Reader = file
	if strings.HasSuffix(strings.ToLower(filePath), ".zstd") {
		decoder, zstdErr := zstd.NewReader(file)
		if zstdErr != nil {
			return nil, zstdErr
		}
		defer decoder.Close()
		stream = decoder
	}

	reader := bufio.NewReaderSize(stream, 64*1024)
	headerRaw, headerErr := readNextLine(reader)
	if len(headerRaw) == 0 {
		if headerErr != nil {
			return nil, headerErr
		}
		return nil, errors.New("empty session file")
	}
	var header headerLineDoc
	if err := json.Unmarshal(headerRaw, &header); err != nil {
		return nil, err
	}
	if header.Type != "" && header.Type != "session" {
		return nil, errors.New("unexpected session header type")
	}

	sessionID := strings.TrimSpace(header.ID)
	if sessionID == "" {
		sessionID = filepath.Base(filepath.Dir(filePath))
	}
	createdAt := header.CreatedAt
	if createdAt <= 0 {
		createdAt = fallbackModTimeMs
	}
	updatedAt := createdAt

	parsed := &ParsedSession{
		Summary: SessionSummary{
			ID:              sessionID,
			Cwd:             strings.TrimSpace(header.Cwd),
			CreatedAt:       createdAt,
			UpdatedAt:       updatedAt,
			Status:          "idle",
			Origin:          strings.TrimSpace(header.Origin),
			ParentSessionID: strings.TrimSpace(header.ParentSession),
			DelegationDepth: header.DelegationDepth,
			FilePath:        filePath,
		},
		Turns:           []Turn{},
		UsageEvents:     []UsageEvent{},
		ApprovalHistory: []ApprovalRecord{},
	}

	explicitTitle := ""
	firstUserText := ""
	lastAssistantText := ""
	approvalIndex := map[string]int{}
	syntheticTurnNum := 0
	syntheticItemSeq := 0

	nextItemID := func(prefix string) string {
		syntheticItemSeq++
		return fmt.Sprintf("%s-%d", prefix, syntheticItemSeq)
	}

	ensureTurn := func(turnNum int, timestamp int64) *Turn {
		if turnNum > 0 {
			for idx := len(parsed.Turns) - 1; idx >= 0; idx-- {
				if parsed.Turns[idx].TurnNumber == turnNum {
					return &parsed.Turns[idx]
				}
			}
			turn := Turn{
				ID:         fmt.Sprintf("turn-%d", turnNum),
				Index:      len(parsed.Turns),
				TurnNumber: turnNum,
				Status:     "completed",
				StartedAt:  timestamp,
				Items:      []Item{},
			}
			parsed.Turns = append(parsed.Turns, turn)
			return &parsed.Turns[len(parsed.Turns)-1]
		}
		if len(parsed.Turns) > 0 {
			return &parsed.Turns[len(parsed.Turns)-1]
		}
		syntheticTurnNum++
		turn := Turn{
			ID:         fmt.Sprintf("turn-%d", syntheticTurnNum),
			Index:      len(parsed.Turns),
			TurnNumber: syntheticTurnNum,
			Status:     "completed",
			StartedAt:  timestamp,
			Items:      []Item{},
		}
		parsed.Turns = append(parsed.Turns, turn)
		return &parsed.Turns[len(parsed.Turns)-1]
	}

	upsertToolCall := func(turn *Turn, callID string, toolName string, rawArgs json.RawMessage) *Item {
		argsText := stringifyToolArguments(rawArgs)
		if callID != "" {
			for idx := range turn.Items {
				if turn.Items[idx].Type == "tool_call" && turn.Items[idx].CallID == callID {
					if turn.Items[idx].ToolName == "" && toolName != "" {
						turn.Items[idx].ToolName = toolName
					}
					if turn.Items[idx].Arguments == "" && argsText != "" {
						turn.Items[idx].Arguments = argsText
					}
					return &turn.Items[idx]
				}
			}
		}
		itemID := callID
		if itemID == "" {
			itemID = nextItemID("tool")
		}
		turn.Items = append(turn.Items, Item{
			ID:        itemID,
			Type:      "tool_call",
			CallID:    callID,
			ToolName:  toolName,
			Arguments: argsText,
			Status:    "running",
		})
		return &turn.Items[len(turn.Items)-1]
	}

	findToolCallAcrossTurns := func(callID string) *Item {
		if callID == "" {
			return nil
		}
		for turnIdx := len(parsed.Turns) - 1; turnIdx >= 0; turnIdx-- {
			for itemIdx := len(parsed.Turns[turnIdx].Items) - 1; itemIdx >= 0; itemIdx-- {
				if parsed.Turns[turnIdx].Items[itemIdx].Type == "tool_call" &&
					parsed.Turns[turnIdx].Items[itemIdx].CallID == callID {
					return &parsed.Turns[turnIdx].Items[itemIdx]
				}
			}
		}
		return nil
	}

	if headerErr == nil {
		for {
			lineRaw, lineErr := readNextLine(reader)
			if len(lineRaw) > 0 {
				var event sessionEventDoc
				if unmarshalErr := json.Unmarshal(lineRaw, &event); unmarshalErr != nil {
					break
				}
				if event.Time > updatedAt {
					updatedAt = event.Time
				}
				switch event.Type {
				case "permission/preset":
					var payload permissionPresetDataDoc
					if json.Unmarshal(event.Data, &payload) == nil && strings.TrimSpace(payload.Preset) != "" {
						parsed.Summary.PermissionPreset = strings.TrimSpace(payload.Preset)
					}
				case "request/header":
					var payload requestHeaderDataDoc
					if json.Unmarshal(event.Data, &payload) == nil {
						if payload.Header.Config.Provider != "" {
							parsed.Summary.Provider = payload.Header.Config.Provider
						}
						if payload.Header.Config.Model != "" {
							parsed.Summary.Model = payload.Header.Config.Model
						}
						if payload.Header.Config.ReasoningEffort != "" {
							parsed.Summary.ReasoningEffort = payload.Header.Config.ReasoningEffort
						}
					}
				case "request/context":
					var payload requestContextDataDoc
					if json.Unmarshal(event.Data, &payload) == nil {
						if payload.Provider != "" {
							parsed.Summary.Provider = payload.Provider
						}
						if payload.Model != "" {
							parsed.Summary.Model = payload.Model
						}
					}
				case "session/title":
					var payload sessionTitleDataDoc
					if json.Unmarshal(event.Data, &payload) == nil && strings.TrimSpace(payload.Title) != "" {
						explicitTitle = strings.TrimSpace(payload.Title)
					}
				case "turn/start":
					var payload turnStartDataDoc
					if json.Unmarshal(event.Data, &payload) == nil {
						turn := ensureTurn(payload.Turn, event.Time)
						turn.Status = "running"
						if turn.StartedAt == 0 && event.Time > 0 {
							turn.StartedAt = event.Time
						}
					}
				case "turn/end":
					var payload turnEndDataDoc
					if json.Unmarshal(event.Data, &payload) == nil {
						turn := ensureTurn(payload.Turn, event.Time)
						turn.CompletedAt = event.Time
						turn.Status = mapTurnEndStatus(payload.Reason.Kind)
						if payload.Reason.Error != nil && (payload.Reason.Error.Message != "" || payload.Reason.Error.Code != "") {
							errText := formatReasonError(payload.Reason.Error.Code, payload.Reason.Error.Message)
							turn.Items = append(turn.Items, Item{
								ID:      nextItemID("error"),
								Type:    "error",
								Text:    errText,
								IsError: true,
								Status:  "error",
							})
						}
					}
				case "user/message":
					msg := decodeUserMessage(event.Data)
					if msg != nil && isVisibleUserSource(msg.Source.Kind) {
						text := renderUserContent(msg.Content)
						if text != "" {
							turn := ensureTurn(0, event.Time)
							itemID := strings.TrimSpace(msg.ID)
							if itemID == "" {
								itemID = nextItemID("user")
							}
							turn.Items = append(turn.Items, Item{
								ID:     itemID,
								Type:   "user_message",
								Text:   text,
								Status: "completed",
							})
							if firstUserText == "" {
								firstUserText = text
							}
						}
					}
				case "assistant/message":
					var payload assistantMessageDataDoc
					if json.Unmarshal(event.Data, &payload) == nil {
						turn := ensureTurn(payload.Turn, event.Time)
						if payload.Message.Source.Provider != "" {
							parsed.Summary.Provider = payload.Message.Source.Provider
							turn.Provider = payload.Message.Source.Provider
						}
						if payload.Message.Source.Model != "" {
							parsed.Summary.Model = payload.Message.Source.Model
							turn.Model = payload.Message.Source.Model
						}
						msgID := strings.TrimSpace(payload.Message.ID)
						if msgID == "" {
							msgID = nextItemID("assistant")
						}
						for blockIdx, block := range payload.Message.Content {
							switch block.Type {
							case "reasoning":
								if block.Text != "" {
									turn.Items = append(turn.Items, Item{
										ID:     fmt.Sprintf("%s-reasoning-%d", msgID, blockIdx),
										Type:   "reasoning",
										Text:   block.Text,
										Status: "completed",
									})
								}
							case "text":
								if block.Text != "" {
									turn.Items = append(turn.Items, Item{
										ID:     fmt.Sprintf("%s-text-%d", msgID, blockIdx),
										Type:   "agent_message",
										Text:   block.Text,
										Status: "completed",
									})
									lastAssistantText = block.Text
								}
							case "tool-call", "tool_call":
								upsertToolCall(turn, strings.TrimSpace(block.ID), strings.TrimSpace(block.Name), block.Arguments)
							}
						}
						if payload.Usage != nil {
							eventUsage := normalizeDisjointUsage(payload.Usage, event.Time)
							if turn.Usage == nil {
								turn.Usage = &TokenUsage{}
							}
							turn.Usage.InputTokens += eventUsage.InputTokens
							turn.Usage.OutputTokens += eventUsage.OutputTokens
							turn.Usage.CacheReadTokens += eventUsage.CacheReadTokens
							turn.Usage.CacheWriteTokens += eventUsage.CacheWriteTokens
							turn.Usage.ReasoningTokens += eventUsage.ReasoningTokens
							turn.Usage.TotalTokens += eventUsage.TotalTokens
							parsed.Summary.TokensUsed += eventUsage.TotalTokens
							parsed.UsageEvents = append(parsed.UsageEvents, eventUsage)
						}
					}
				case "tool/call":
					var payload toolCallDataDoc
					if json.Unmarshal(event.Data, &payload) == nil {
						turn := ensureTurn(payload.Turn, event.Time)
						upsertToolCall(turn, strings.TrimSpace(payload.CallID), strings.TrimSpace(payload.Name), payload.Arguments)
					}
				case "tool/result":
					var payload toolResultDataDoc
					if json.Unmarshal(event.Data, &payload) == nil {
						turn := ensureTurn(payload.Turn, event.Time)
						callID := strings.TrimSpace(payload.Message.ToolCallID)
						outputText := renderContentText(payload.Message.Content)
						isErr := payload.Message.IsError || payload.Error != nil
						if payload.Error != nil {
							errDetail := formatToolResultError(payload.Error.Code, payload.Error.Reason, payload.Error.Message)
							if outputText == "" {
								outputText = errDetail
							} else if errDetail != "" && !strings.Contains(outputText, errDetail) {
								outputText = outputText + "\n" + errDetail
							}
						}
						status := "completed"
						if isErr {
							status = "error"
						}
						target := findToolCallAcrossTurns(callID)
						if target == nil {
							target = upsertToolCall(turn, callID, "", nil)
						}
						target.Output = outputText
						target.IsError = isErr
						target.Status = status
					}
				case "approval/asked":
					var payload approvalAskedDataDoc
					if json.Unmarshal(event.Data, &payload) == nil && payload.ID != "" {
						approvalIndex[payload.ID] = len(parsed.ApprovalHistory)
						parsed.ApprovalHistory = append(parsed.ApprovalHistory, ApprovalRecord{
							ID:       payload.ID,
							ToolName: payload.ToolName,
							CallID:   payload.CallID,
							Reason:   payload.Reason,
						})
					}
				case "approval/decided":
					var payload approvalDecidedDataDoc
					if json.Unmarshal(event.Data, &payload) == nil && payload.ID != "" {
						if idx, exists := approvalIndex[payload.ID]; exists {
							parsed.ApprovalHistory[idx].Outcome = payload.Outcome
						}
					}
				}
			}
			if lineErr != nil {
				break
			}
		}
	}

	parsed.Summary.UpdatedAt = updatedAt
	if explicitTitle != "" {
		parsed.Summary.Title = explicitTitle
	} else if firstUserText != "" {
		parsed.Summary.Title = truncateRunes(collapseWhitespace(firstUserText), 72)
	} else {
		parsed.Summary.Title = parsed.Summary.ID
	}

	if lastAssistantText != "" {
		parsed.Summary.Preview = truncateRunes(collapseWhitespace(lastAssistantText), 140)
	} else if firstUserText != "" {
		parsed.Summary.Preview = truncateRunes(collapseWhitespace(firstUserText), 140)
	}

	if len(parsed.Turns) > 0 && parsed.Turns[len(parsed.Turns)-1].Status == "error" {
		parsed.Summary.Status = "error"
	}

	return parsed, nil
}

func readNextLine(reader *bufio.Reader) ([]byte, error) {
	for {
		line, err := reader.ReadBytes('\n')
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) > 0 {
			return trimmed, err
		}
		if err != nil {
			return nil, err
		}
	}
}

func decodeUserMessage(raw json.RawMessage) *userMessageDoc {
	var direct userMessageDoc
	if json.Unmarshal(raw, &direct) == nil && (len(direct.Content) > 0 || direct.Role == "user") {
		return &direct
	}
	var wrapped wrappedUserMessageDoc
	if json.Unmarshal(raw, &wrapped) == nil && wrapped.Message != nil {
		return wrapped.Message
	}
	return nil
}

func isVisibleUserSource(kind string) bool {
	normalized := strings.ToLower(strings.TrimSpace(kind))
	switch normalized {
	case "runtime-context", "skill-catalog", "time-context", "system-reminder", "context", "memory-context", "environment-context":
		return false
	default:
		return true
	}
}

func renderUserContent(blocks []contentBlockDoc) string {
	parts := make([]string, 0, len(blocks))
	for _, block := range blocks {
		switch block.Type {
		case "text":
			if trimmed := strings.TrimSpace(block.Text); trimmed != "" {
				parts = append(parts, block.Text)
			}
		case "image":
			label := strings.TrimSpace(block.Name)
			if label == "" {
				label = strings.TrimSpace(block.MediaType)
			}
			if label == "" {
				parts = append(parts, "[Image]")
			} else {
				parts = append(parts, "[Image: "+label+"]")
			}
		case "file":
			label := strings.TrimSpace(block.Name)
			if label == "" {
				parts = append(parts, "[File]")
			} else {
				parts = append(parts, "[File: "+label+"]")
			}
		}
	}
	return strings.TrimSpace(strings.Join(parts, "\n"))
}

func renderContentText(blocks []contentBlockDoc) string {
	parts := make([]string, 0, len(blocks))
	for _, block := range blocks {
		switch block.Type {
		case "text":
			if block.Text != "" {
				parts = append(parts, block.Text)
			}
		case "image":
			parts = append(parts, "[Image]")
		case "file":
			if block.Name != "" {
				parts = append(parts, "[File: "+block.Name+"]")
			} else {
				parts = append(parts, "[File]")
			}
		}
	}
	return strings.Join(parts, "\n")
}

func stringifyToolArguments(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return ""
	}
	if trimmed[0] == '"' {
		var asString string
		if json.Unmarshal(trimmed, &asString) == nil {
			return asString
		}
	}
	return string(trimmed)
}

func normalizeDisjointUsage(raw *usageDoc, timestamp int64) UsageEvent {
	total := raw.TotalTokens
	if total <= 0 {
		total = raw.InputTokens + raw.OutputTokens + raw.CacheReadTokens + raw.CacheWriteTokens
	}
	return UsageEvent{
		Timestamp:        timestamp,
		InputTokens:      raw.InputTokens,
		OutputTokens:     raw.OutputTokens,
		CacheReadTokens:  raw.CacheReadTokens,
		CacheWriteTokens: raw.CacheWriteTokens,
		ReasoningTokens:  raw.ReasoningTokens,
		TotalTokens:      total,
	}
}

func mapTurnEndStatus(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "error":
		return "error"
	case "interrupted", "aborted":
		return "interrupted"
	case "blocked":
		return "blocked"
	default:
		return "completed"
	}
}

func formatReasonError(code string, message string) string {
	trimmedCode := strings.TrimSpace(code)
	trimmedMsg := strings.TrimSpace(message)
	if trimmedCode != "" && trimmedMsg != "" {
		return trimmedCode + ": " + trimmedMsg
	}
	if trimmedMsg != "" {
		return trimmedMsg
	}
	return trimmedCode
}

func formatToolResultError(code string, reason string, message string) string {
	parts := []string{}
	for _, value := range []string{code, reason, message} {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	return strings.Join(parts, ": ")
}

func isSubagentSession(summary SessionSummary) bool {
	return strings.EqualFold(summary.Origin, "subagent") || summary.DelegationDepth > 0
}

func mergeWorkspaceMetadata(summary SessionSummary, workspaceIndex WorkspaceIndex) SessionSummary {
	merged := summary
	if workspaceID, exists := workspaceIndex.SessionWorkspace[merged.ID]; exists {
		merged.WorkspaceID = workspaceID
		if merged.Cwd == "" {
			if workspaceRecord, found := workspaceIndex.ByID[workspaceID]; found {
				merged.Cwd = workspaceRecord.Path
			}
		}
	}
	if workspaceIndex.Archived[merged.ID] {
		merged.Archived = true
	}
	if workspaceIndex.Pinned[merged.ID] {
		merged.Pinned = true
	}
	return merged
}

func matchesSearch(summary SessionSummary, needle string) bool {
	candidates := []string{
		summary.ID,
		summary.Title,
		summary.Preview,
		summary.Cwd,
		summary.Provider,
		summary.Model,
	}
	for _, field := range candidates {
		if strings.Contains(strings.ToLower(field), needle) {
			return true
		}
	}
	return false
}

func normalizePathCompare(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	cleaned := filepath.Clean(trimmed)
	if runtime.GOOS == "windows" {
		return strings.ToLower(cleaned)
	}
	return cleaned
}

func parseOffsetCursor(cursor string) int {
	trimmed := strings.TrimSpace(cursor)
	if trimmed == "" {
		return 0
	}
	trimmed = strings.TrimPrefix(trimmed, "offset:")
	offset, err := strconv.Atoi(trimmed)
	if err != nil || offset < 0 {
		return 0
	}
	return offset
}

func collapseWhitespace(raw string) string {
	return strings.Join(strings.Fields(raw), " ")
}

func truncateRunes(raw string, maxRunes int) string {
	runes := []rune(raw)
	if len(runes) <= maxRunes {
		return raw
	}
	if maxRunes <= 3 {
		return string(runes[:maxRunes])
	}
	return string(runes[:maxRunes-3]) + "..."
}

func cloneTurns(source []Turn) []Turn {
	cloned := make([]Turn, len(source))
	for idx, turn := range source {
		copyTurn := turn
		if len(turn.Items) > 0 {
			copyTurn.Items = make([]Item, len(turn.Items))
			copy(copyTurn.Items, turn.Items)
		} else {
			copyTurn.Items = []Item{}
		}
		if turn.Usage != nil {
			copyUsage := *turn.Usage
			copyTurn.Usage = &copyUsage
		}
		cloned[idx] = copyTurn
	}
	return cloned
}
