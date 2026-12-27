package sessions

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type WorkspaceRecord struct {
	ID         string
	Path       string
	Title      string
	SessionIDs []string
	CreatedAt  string
	UpdatedAt  string
}

type WorkspaceIndex struct {
	Workspaces       []WorkspaceRecord
	ByID             map[string]WorkspaceRecord
	SessionWorkspace map[string]string
	Archived         map[string]bool
	Pinned           map[string]bool
	PinnedOrder      map[string]int
}

type workspaceStorageFile struct {
	Unit   string               `json:"unit"`
	Global *workspaceGlobalFile `json:"global"`
	Tables *workspaceTablesFile `json:"tables"`
}

type workspaceGlobalFile struct {
	Initialized        bool     `json:"initialized"`
	DefaultWorkspaceID string   `json:"defaultWorkspaceId"`
	WorkspaceIDs       []string `json:"workspaceIds"`
	ArchivedSessionIDs []string `json:"archivedSessionIds"`
	PinnedSessionIDs   []string `json:"pinnedSessionIds"`
}

type workspaceTablesFile struct {
	Workspaces map[string]workspaceEntryFile `json:"workspaces"`
}

type workspaceEntryFile struct {
	Path       string   `json:"path"`
	Title      string   `json:"title"`
	SessionIDs []string `json:"sessionIds"`
	CreatedAt  string   `json:"createdAt"`
	UpdatedAt  string   `json:"updatedAt"`
}

func ReadWorkspaceIndex(homePath string) WorkspaceIndex {
	index := WorkspaceIndex{
		Workspaces:       []WorkspaceRecord{},
		ByID:             map[string]WorkspaceRecord{},
		SessionWorkspace: map[string]string{},
		Archived:         map[string]bool{},
		Pinned:           map[string]bool{},
		PinnedOrder:      map[string]int{},
	}
	if strings.TrimSpace(homePath) == "" {
		return index
	}
	raw, err := os.ReadFile(filepath.Join(homePath, "storages", "workspace.json"))
	if err != nil || len(raw) == 0 {
		return index
	}
	var doc workspaceStorageFile
	if err := json.Unmarshal(raw, &doc); err != nil {
		return index
	}

	orderedIDs := []string{}
	if doc.Global != nil {
		orderedIDs = doc.Global.WorkspaceIDs
		for _, sessionID := range doc.Global.ArchivedSessionIDs {
			trimmed := strings.TrimSpace(sessionID)
			if trimmed != "" {
				index.Archived[trimmed] = true
			}
		}
		for rank, sessionID := range doc.Global.PinnedSessionIDs {
			trimmed := strings.TrimSpace(sessionID)
			if trimmed != "" {
				index.Pinned[trimmed] = true
				if _, exists := index.PinnedOrder[trimmed]; !exists {
					index.PinnedOrder[trimmed] = rank
				}
			}
		}
	}

	if doc.Tables == nil || len(doc.Tables.Workspaces) == 0 {
		return index
	}

	seenWorkspaces := map[string]bool{}
	appendWorkspace := func(workspaceID string, entry workspaceEntryFile) {
		if seenWorkspaces[workspaceID] {
			return
		}
		seenWorkspaces[workspaceID] = true
		copiedSessions := make([]string, 0, len(entry.SessionIDs))
		for _, sessionID := range entry.SessionIDs {
			trimmed := strings.TrimSpace(sessionID)
			if trimmed == "" {
				continue
			}
			copiedSessions = append(copiedSessions, trimmed)
			if _, mapped := index.SessionWorkspace[trimmed]; !mapped {
				index.SessionWorkspace[trimmed] = workspaceID
			}
		}
		record := WorkspaceRecord{
			ID:         workspaceID,
			Path:       strings.TrimSpace(entry.Path),
			Title:      strings.TrimSpace(entry.Title),
			SessionIDs: copiedSessions,
			CreatedAt:  strings.TrimSpace(entry.CreatedAt),
			UpdatedAt:  strings.TrimSpace(entry.UpdatedAt),
		}
		index.ByID[workspaceID] = record
		index.Workspaces = append(index.Workspaces, record)
	}

	for _, workspaceID := range orderedIDs {
		if entry, exists := doc.Tables.Workspaces[workspaceID]; exists {
			appendWorkspace(workspaceID, entry)
		}
	}

	remainingIDs := make([]string, 0, len(doc.Tables.Workspaces))
	for workspaceID := range doc.Tables.Workspaces {
		if !seenWorkspaces[workspaceID] {
			remainingIDs = append(remainingIDs, workspaceID)
		}
	}
	sort.Slice(remainingIDs, func(leftIdx int, rightIdx int) bool {
		leftEntry := doc.Tables.Workspaces[remainingIDs[leftIdx]]
		rightEntry := doc.Tables.Workspaces[remainingIDs[rightIdx]]
		if leftEntry.UpdatedAt != rightEntry.UpdatedAt {
			return leftEntry.UpdatedAt > rightEntry.UpdatedAt
		}
		return remainingIDs[leftIdx] < remainingIDs[rightIdx]
	})
	for _, workspaceID := range remainingIDs {
		appendWorkspace(workspaceID, doc.Tables.Workspaces[workspaceID])
	}
	return index
}
