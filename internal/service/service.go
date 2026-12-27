package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/scienceol/liyanlabs-plugin-deepseek-harness/internal/discovery"
	"github.com/scienceol/liyanlabs-plugin-deepseek-harness/internal/dshweb"
	"github.com/scienceol/liyanlabs-plugin-deepseek-harness/internal/sessions"
	"github.com/scienceol/liyanlabs-plugin-deepseek-harness/internal/usage"
)

const maxPayloadBytes = 220 << 10

type CallContext struct {
	WorkspaceWorkdir string
}

type Options struct {
	ConfiguredHome   string
	ConfiguredBinary string
	IncludeWSL       bool
	Env              *discovery.EnvSnapshot
}

type Service struct {
	configuredHome   string
	configuredBinary string
	includeWSL       bool
	env              discovery.EnvSnapshot
	sessionStore     *sessions.Store
	webManager       *dshweb.Manager

	probeMu     sync.Mutex
	cachedProbe *discovery.RuntimeProbe
	probeUntil  time.Time

	loginMu       sync.Mutex
	loginByHome   map[string]AuthLoginStateDTO
	homeByLoginID map[string]string
}

func New(options Options) *Service {
	env := discovery.ResolveEnvironment()
	if options.Env != nil {
		env = *options.Env
	}
	svc := &Service{
		configuredHome:   strings.TrimSpace(options.ConfiguredHome),
		configuredBinary: strings.TrimSpace(options.ConfiguredBinary),
		includeWSL:       options.IncludeWSL,
		env:              env,
		sessionStore:     sessions.NewStore(),
		loginByHome:      map[string]AuthLoginStateDTO{},
		homeByLoginID:    map[string]string{},
	}
	svc.webManager = dshweb.NewManager(func(ctx context.Context) (string, error) {
		probe := svc.probeRuntime(ctx, false)
		if !probe.Available || probe.BinaryPath == "" {
			if probe.Error != "" {
				return "", errors.New(probe.Error)
			}
			return "", errors.New("DeepSeek Harness CLI is unavailable on this device")
		}
		if !probe.WebSupported {
			return "", errors.New("installed DeepSeek Harness CLI does not support dsh web")
		}
		return probe.BinaryPath, nil
	}, env)
	return svc
}

func (svc *Service) Close() error {
	if svc == nil || svc.webManager == nil {
		return nil
	}
	return svc.webManager.Close()
}

func (svc *Service) InjectWebClientForTesting(homeDir string, client *dshweb.Client) {
	svc.webManager.InjectClientForTesting(homeDir, client)
}

func (svc *Service) Dispatch(ctx context.Context, toolName string, rawArgs json.RawMessage, callCtx CallContext) (any, error) {
	switch toolName {
	case "deepseek_harness.overview":
		return svc.handleOverview(ctx, rawArgs)
	case "deepseek_harness.account.status":
		return svc.handleAccountStatus(ctx, rawArgs)
	case "deepseek_harness.threads.list":
		return svc.handleThreadsList(ctx, rawArgs)
	case "deepseek_harness.thread.read":
		return svc.handleThreadRead(ctx, rawArgs)
	case "deepseek_harness.turn.poll":
		return svc.handleTurnPoll(ctx, rawArgs)
	case "deepseek_harness.models.list":
		return svc.handleModelsList(ctx, rawArgs)
	case "deepseek_harness.auth.login_status":
		return svc.handleAuthLoginStatus(ctx, rawArgs)
	case "deepseek_harness.task.status":
		return svc.handleTaskStatus(ctx, rawArgs)
	case "deepseek_harness.thread.start":
		return svc.handleThreadStart(ctx, rawArgs, callCtx)
	case "deepseek_harness.turn.send":
		return svc.handleTurnSend(ctx, rawArgs)
	case "deepseek_harness.turn.steer":
		return svc.handleTurnSteer(ctx, rawArgs)
	case "deepseek_harness.turn.cancel":
		return svc.handleTurnCancel(ctx, rawArgs)
	case "deepseek_harness.approval.respond":
		return svc.handleApprovalRespond(ctx, rawArgs)
	case "deepseek_harness.thread.manage":
		return svc.handleThreadManage(ctx, rawArgs)
	case "deepseek_harness.auth.login_start":
		return svc.handleAuthLoginStart(ctx, rawArgs)
	case "deepseek_harness.auth.login_cancel":
		return svc.handleAuthLoginCancel(ctx, rawArgs)
	default:
		return nil, fmt.Errorf("unknown deepseek_harness tool: %s", toolName)
	}
}

func (svc *Service) probeRuntime(ctx context.Context, force bool) discovery.RuntimeProbe {
	svc.probeMu.Lock()
	if !force && svc.cachedProbe != nil && time.Now().Before(svc.probeUntil) {
		probe := *svc.cachedProbe
		svc.probeMu.Unlock()
		return probe
	}
	svc.probeMu.Unlock()

	probe := discovery.DiscoverBinary(ctx, svc.configuredBinary, svc.env)
	svc.probeMu.Lock()
	svc.cachedProbe = &probe
	svc.probeUntil = time.Now().Add(45 * time.Second)
	svc.probeMu.Unlock()
	return probe
}

func (svc *Service) discoverHomes(ctx context.Context) ([]discovery.Home, string) {
	return discovery.DiscoverHomes(ctx, discovery.HomeOptions{
		ConfiguredHome: svc.configuredHome,
		IncludeWSL:     svc.includeWSL,
		Env:            svc.env,
	})
}

func (svc *Service) resolveHome(ctx context.Context, requestedHomeID string) (discovery.Home, error) {
	homes, defaultHomeID := svc.discoverHomes(ctx)
	if len(homes) == 0 {
		return discovery.Home{}, errors.New("no DeepSeek Harness home directory found on this device")
	}
	targetID := strings.TrimSpace(requestedHomeID)
	if targetID == "" {
		targetID = defaultHomeID
	}
	for _, home := range homes {
		if home.HomeID == targetID {
			return home, nil
		}
	}
	return discovery.Home{}, fmt.Errorf("DeepSeek Harness home not found: %s", targetID)
}

func (svc *Service) acquireWebClient(ctx context.Context, homeDir string) (*dshweb.Client, error) {
	return svc.webManager.Acquire(ctx, homeDir)
}

func decodeStrictArgs(raw json.RawMessage, target any) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if trimmed[0] != '{' {
		return errors.New("tool arguments must be a JSON object")
	}
	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("invalid tool arguments: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("invalid trailing tokens in tool arguments")
	}
	return nil
}

func (svc *Service) handleOverview(ctx context.Context, rawArgs json.RawMessage) (OverviewDTO, error) {
	var empty struct{}
	if err := decodeStrictArgs(rawArgs, &empty); err != nil {
		return OverviewDTO{}, err
	}
	probe := svc.probeRuntime(ctx, false)
	homes, defaultHomeID := svc.discoverHomes(ctx)
	homeDTOs := make([]HomeSummaryDTO, 0, len(homes))
	for _, home := range homes {
		homeDTOs = append(homeDTOs, HomeSummaryDTO{
			HomeID:                 home.HomeID,
			Label:                  home.Label,
			Kind:                   string(home.Kind),
			Distro:                 home.Distro,
			AuthMode:               home.Credentials.AuthMode,
			AccountGrantConfigured: home.Credentials.AccountGrantConfigured,
			APIKeyConfigured:       home.Credentials.APIKeyConfigured,
			HasDeepSeekAPIKeyEnv:   home.Credentials.HasDeepSeekAPIKeyEnv,
			CordisPatchPresent:     home.Credentials.CordisPatchPresent,
		})
	}
	return OverviewDTO{
		Runtime: RuntimeStatusDTO{
			Available:    probe.Available,
			Version:      probe.Version,
			WebSupported: probe.WebSupported,
			Error:        probe.Error,
		},
		DefaultHomeID: defaultHomeID,
		Homes:         homeDTOs,
	}, nil
}

func (svc *Service) handleAccountStatus(ctx context.Context, rawArgs json.RawMessage) (AccountStatusDTO, error) {
	var input AccountStatusInput
	if err := decodeStrictArgs(rawArgs, &input); err != nil {
		return AccountStatusDTO{}, err
	}
	home, err := svc.resolveHome(ctx, input.HomeID)
	if err != nil {
		return AccountStatusDTO{}, err
	}
	now := time.Now()
	localStats := convertLocalStats(usage.ComputeLocalStats(svc.sessionStore, home.Dir, now))

	accountStatus := "signed-out"
	if home.Credentials.AccountGrantConfigured {
		accountStatus = "credential-stored"
	}
	dto := AccountStatusDTO{
		HomeID:               home.HomeID,
		AuthMode:             home.Credentials.AuthMode,
		AccountStatus:        accountStatus,
		ProfileStatus:        "unavailable",
		BalanceStatus:        "unavailable",
		APIKeyConfigured:     home.Credentials.APIKeyConfigured,
		HasDeepSeekAPIKeyEnv: home.Credentials.HasDeepSeekAPIKeyEnv,
		CordisPatchPresent:   home.Credentials.CordisPatchPresent,
		LocalStats:           localStats,
		FetchedAt:            now.UnixMilli(),
	}

	if stored, hasStored := svc.getStoredLogin(home.HomeID); hasStored {
		copied := stored
		dto.Attempt = &copied
	}

	client, hasLive := svc.webManager.GetExisting(home.Dir)
	if !hasLive && (input.Refresh || home.Credentials.AccountGrantConfigured) {
		if probe := svc.probeRuntime(ctx, false); probe.Available && probe.WebSupported {
			liveCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			acquired, acqErr := svc.webManager.Acquire(liveCtx, home.Dir)
			cancel()
			if acqErr == nil && acquired != nil {
				client = acquired
				hasLive = true
			} else if acqErr != nil {
				dto.Warnings = append(dto.Warnings, "Live DeepSeek Harness account query unavailable; showing local status.")
			}
		}
	}

	if hasLive && client != nil {
		liveCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()
		stateResp, stateErr := client.AccountGetState(liveCtx)
		if stateErr != nil {
			dto.Warnings = append(dto.Warnings, "Failed to query live DeepSeek account state.")
		} else {
			if normalized := normalizeAccountCredentialStatus(stateResp.Status); normalized != "" {
				dto.AccountStatus = normalized
			}
			if dto.AccountStatus == "credential-stored" {
				dto.AuthMode = "account"
			} else if !home.Credentials.APIKeyConfigured && !home.Credentials.HasDeepSeekAPIKeyEnv {
				dto.AuthMode = "none"
			}
			if stateResp.Links != nil {
				usageURL := sanitizeExternalHTTPSURL(stateResp.Links.UsageURL)
				topUpURL := sanitizeExternalHTTPSURL(stateResp.Links.TopUpURL)
				if usageURL != "" || topUpURL != "" {
					dto.Links = &AccountLinksDTO{
						UsageURL: usageURL,
						TopUpURL: topUpURL,
					}
				}
			}
			if stateResp.Attempt != nil {
				mapped := mapSignInAttempt(home.HomeID, stateResp.Attempt)
				svc.recordLoginState(mapped)
				dto.Attempt = &mapped
			}
			if dto.AccountStatus == "credential-stored" {
				profileResp, profileErr := client.AccountGetProfile(liveCtx)
				if profileErr != nil {
					dto.ProfileStatus = "failed"
					dto.Warnings = append(dto.Warnings, "Failed to fetch DeepSeek account profile.")
				} else if profileResp != nil {
					switch profileResp.Status {
					case "ready":
						if profileResp.Value != nil {
							dto.ProfileStatus = "ready"
							dto.Profile = &AccountProfileDTO{
								ID:        derefString(profileResp.Value.ID),
								Name:      derefString(profileResp.Value.Name),
								Contact:   derefString(profileResp.Value.Contact),
								AvatarURL: sanitizeExternalHTTPSURL(derefString(profileResp.Value.AvatarURL)),
							}
						}
					case "failed":
						dto.ProfileStatus = "failed"
					}
				}

				balanceResp, balanceErr := client.AccountGetBalance(liveCtx)
				if balanceErr != nil {
					dto.BalanceStatus = "failed"
					dto.Warnings = append(dto.Warnings, "Failed to fetch DeepSeek wallet balance.")
				} else if balanceResp != nil {
					switch balanceResp.Status {
					case "ready":
						dto.BalanceStatus = "ready"
						dto.Wallets = convertWallets(balanceResp.Value)
						dto.BonusWallets = convertWallets(balanceResp.BonusWallets)
					case "failed":
						dto.BalanceStatus = "failed"
					}
				}
			}
		}
	}

	return dto, nil
}

func (svc *Service) handleThreadsList(ctx context.Context, rawArgs json.RawMessage) (ThreadsListDTO, error) {
	var input ThreadsListInput
	if err := decodeStrictArgs(rawArgs, &input); err != nil {
		return ThreadsListDTO{}, err
	}
	home, err := svc.resolveHome(ctx, input.HomeID)
	if err != nil {
		return ThreadsListDTO{}, err
	}
	listResult, err := svc.sessionStore.ListSessions(home.Dir, sessions.ListFilter{
		Cursor:   input.Cursor,
		Limit:    input.Limit,
		Cwd:      input.Cwd,
		Archived: input.Archived,
		Search:   input.Search,
	})
	if err != nil {
		return ThreadsListDTO{}, err
	}

	liveRunning := map[string]bool{}
	var liveClient *dshweb.Client
	if existing, exists := svc.webManager.GetExisting(home.Dir); exists && existing != nil {
		liveClient = existing
		liveCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		if liveList, listErr := existing.SessionList(liveCtx); listErr == nil {
			for _, item := range liveList.Items {
				if item.Running {
					liveRunning[item.SessionID] = true
				}
			}
		}
		cancel()
	}

	threads := make([]ThreadSummaryDTO, 0, len(listResult.Sessions))
	for _, summary := range listResult.Sessions {
		dto := convertThreadSummary(summary)
		if liveClient != nil {
			snap := liveClient.Poll(summary.ID, 0)
			if snap.WriterHeld {
				dto.WriterHeld = true
				dto.Status = "external_active"
			} else if liveRunning[summary.ID] || snap.State == "running" {
				dto.Status = "running"
			}
		}
		threads = append(threads, dto)
	}

	workspaces := make([]WorkspaceSummaryDTO, 0, len(listResult.Workspaces))
	for _, ws := range listResult.Workspaces {
		workspaces = append(workspaces, WorkspaceSummaryDTO{
			ID:    ws.ID,
			Path:  ws.Path,
			Title: ws.Title,
		})
	}

	return ThreadsListDTO{
		HomeID:     home.HomeID,
		Threads:    threads,
		NextCursor: listResult.NextCursor,
		Workspaces: workspaces,
		Total:      listResult.Total,
	}, nil
}

func (svc *Service) handleThreadRead(ctx context.Context, rawArgs json.RawMessage) (ThreadReadDTO, error) {
	var input ThreadReadInput
	if err := decodeStrictArgs(rawArgs, &input); err != nil {
		return ThreadReadDTO{}, err
	}
	threadID := strings.TrimSpace(input.ThreadID)
	if threadID == "" {
		return ThreadReadDTO{}, errors.New("threadId is required")
	}
	home, err := svc.resolveHome(ctx, input.HomeID)
	if err != nil {
		return ThreadReadDTO{}, err
	}

	detail, readErr := svc.sessionStore.ReadSession(home.Dir, threadID, input.TurnOffset, input.Limit)
	liveClient, hasLive := svc.webManager.GetExisting(home.Dir)
	if readErr != nil {
		if !hasLive || liveClient == nil {
			return ThreadReadDTO{}, readErr
		}
		snap := liveClient.Poll(threadID, 0)
		if snap.State == "idle" && snap.Cursor == 0 && len(snap.PendingApprovals) == 0 && !snap.WriterHeld {
			liveCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			_, stateErr := liveClient.SessionState(liveCtx, threadID)
			cancel()
			if stateErr != nil {
				return ThreadReadDTO{}, readErr
			}
		}
		nowMs := time.Now().UnixMilli()
		detail = sessions.SessionDetail{
			Summary: sessions.SessionSummary{
				ID:        threadID,
				Title:     threadID,
				CreatedAt: nowMs,
				UpdatedAt: nowMs,
				Status:    "idle",
			},
			Turns: []sessions.Turn{},
		}
	}

	threadDTO := convertThreadSummary(detail.Summary)
	turns := make([]ThreadTurnDTO, 0, len(detail.Turns))
	for _, turn := range detail.Turns {
		turns = append(turns, convertTurn(turn))
	}

	dto := ThreadReadDTO{
		HomeID:           home.HomeID,
		Thread:           threadDTO,
		Turns:            turns,
		TotalTurns:       detail.TotalTurns,
		HasMore:          detail.HasMore,
		PendingApprovals: []PendingApprovalDTO{},
		PermissionPreset: detail.Summary.PermissionPreset,
	}

	if hasLive && liveClient != nil {
		snap := liveClient.Poll(threadID, 0)
		dto.PendingApprovals = convertPendingApprovals(snap.PendingApprovals)
		if snap.PermissionPreset != "" {
			dto.PermissionPreset = snap.PermissionPreset
		}
		if snap.WriterHeld {
			dto.WriterHeld = true
			dto.Thread.WriterHeld = true
			dto.Thread.Status = "external_active"
		} else if snap.State == "running" {
			turnID := snap.TurnID
			if turnID == "" {
				turnID = fmt.Sprintf("turn-%d", maxInt(1, detail.TotalTurns+1))
			}
			dto.Thread.Status = "running"
			dto.ActiveTurn = &ActiveTurnDTO{
				TurnID:    turnID,
				State:     "running",
				Cursor:    snap.Cursor,
				StartedAt: snap.StartedAt,
			}
		}
		if snap.TokensUsed > dto.Thread.TokensUsed {
			dto.Thread.TokensUsed = snap.TokensUsed
		}
	}

	return boundThreadReadDTO(dto), nil
}

func (svc *Service) handleTurnPoll(ctx context.Context, rawArgs json.RawMessage) (TurnPollDTO, error) {
	var input TurnPollInput
	if err := decodeStrictArgs(rawArgs, &input); err != nil {
		return TurnPollDTO{}, err
	}
	threadID := strings.TrimSpace(input.ThreadID)
	if threadID == "" {
		return TurnPollDTO{}, errors.New("threadId is required")
	}
	home, err := svc.resolveHome(ctx, input.HomeID)
	if err != nil {
		return TurnPollDTO{}, err
	}

	liveClient, hasLive := svc.webManager.GetExisting(home.Dir)
	if !hasLive || liveClient == nil {
		return TurnPollDTO{
			HomeID:           home.HomeID,
			ThreadID:         threadID,
			State:            "idle",
			Cursor:           input.AfterCursor,
			Events:           []PollEventDTO{},
			PendingApprovals: []PendingApprovalDTO{},
			WriterHeld:       false,
		}, nil
	}

	snap := liveClient.Poll(threadID, input.AfterCursor)
	dto := TurnPollDTO{
		HomeID:           home.HomeID,
		ThreadID:         threadID,
		TurnID:           snap.TurnID,
		State:            normalizeTurnState(snap.State),
		Cursor:           snap.Cursor,
		Events:           convertPollEvents(snap.Events),
		PendingApprovals: convertPendingApprovals(snap.PendingApprovals),
		WriterHeld:       snap.WriterHeld,
		Truncated:        snap.Truncated,
	}
	return boundTurnPollDTO(dto), nil
}

func (svc *Service) handleModelsList(ctx context.Context, rawArgs json.RawMessage) (ModelsListDTO, error) {
	var input ModelsListInput
	if err := decodeStrictArgs(rawArgs, &input); err != nil {
		return ModelsListDTO{}, err
	}
	home, err := svc.resolveHome(ctx, input.HomeID)
	if err != nil {
		return ModelsListDTO{}, err
	}
	client, err := svc.acquireWebClient(ctx, home.Dir)
	if err != nil {
		return ModelsListDTO{}, err
	}
	catalog, err := client.SessionModelCatalog(ctx)
	if err != nil {
		return ModelsListDTO{}, err
	}
	presetsResp, _ := client.PermissionPresetsCatalog(ctx)

	models := make([]ModelDescriptorDTO, 0, 16)
	for _, group := range catalog.Groups {
		providerName := strings.TrimSpace(group.Name)
		if providerName == "" {
			providerName = group.ID
		}
		for _, modelItem := range group.Models {
			displayName := strings.TrimSpace(modelItem.Name)
			if displayName == "" {
				displayName = modelItem.ID
			}
			efforts := []string{}
			defaultEffort := ""
			if modelItem.Reasoning != nil {
				defaultEffort = strings.TrimSpace(modelItem.Reasoning.DefaultEffort)
				for _, effort := range modelItem.Reasoning.Efforts {
					if trimmedID := strings.TrimSpace(effort.ID); trimmedID != "" {
						efforts = append(efforts, trimmedID)
					}
				}
			}
			models = append(models, ModelDescriptorDTO{
				ID:            modelItem.ID,
				Provider:      group.ID,
				ProviderName:  providerName,
				DisplayName:   displayName,
				Description:   strings.TrimSpace(modelItem.Description),
				Efforts:       efforts,
				DefaultEffort: defaultEffort,
			})
		}
	}

	presets := make([]PermissionPresetDTO, 0, len(presetsResp.Options))
	for _, opt := range presetsResp.Options {
		name := strings.TrimSpace(opt.Name)
		if name == "" {
			name = opt.Value
		}
		presets = append(presets, PermissionPresetDTO{
			Value:       opt.Value,
			Name:        name,
			Description: strings.TrimSpace(opt.Description),
		})
	}

	return ModelsListDTO{
		HomeID:                  home.HomeID,
		DefaultProvider:         strings.TrimSpace(catalog.Default.Provider),
		DefaultModel:            strings.TrimSpace(catalog.Default.Model),
		DefaultEffort:           strings.TrimSpace(catalog.Default.ReasoningEffort),
		Models:                  models,
		DefaultPermissionPreset: strings.TrimSpace(presetsResp.DefaultPreset),
		PermissionPresets:       presets,
	}, nil
}

func (svc *Service) handleThreadStart(ctx context.Context, rawArgs json.RawMessage, callCtx CallContext) (TurnStartResultDTO, error) {
	var input ThreadStartInput
	if err := decodeStrictArgs(rawArgs, &input); err != nil {
		return TurnStartResultDTO{}, err
	}
	prompt := strings.TrimSpace(input.Prompt)
	if prompt == "" {
		return TurnStartResultDTO{}, errors.New("prompt is required")
	}
	home, err := svc.resolveHome(ctx, input.HomeID)
	if err != nil {
		return TurnStartResultDTO{}, err
	}
	client, err := svc.acquireWebClient(ctx, home.Dir)
	if err != nil {
		return TurnStartResultDTO{}, err
	}
	cwd := strings.TrimSpace(input.Cwd)
	workspaceID := strings.TrimSpace(input.WorkspaceID)
	if workspaceID == "" && cwd == "" && strings.TrimSpace(callCtx.WorkspaceWorkdir) != "" {
		cwd = strings.TrimSpace(callCtx.WorkspaceWorkdir)
	}

	created, err := client.SessionCreate(ctx, cwd, workspaceID)
	if err != nil {
		return TurnStartResultDTO{}, err
	}
	sessionID := strings.TrimSpace(created.SessionID)
	if sessionID == "" {
		return TurnStartResultDTO{}, errors.New("dsh web returned an empty sessionId")
	}
	turnID := "turn-1"

	if followErr := client.EnsureSessionFollow(ctx, sessionID); followErr != nil {
		if dshweb.IsWriterHeld(followErr) {
			return TurnStartResultDTO{
				HomeID:     home.HomeID,
				ThreadID:   sessionID,
				TurnID:     turnID,
				State:      "external_active",
				Cursor:     client.CurrentCursor(sessionID),
				WriterHeld: true,
			}, nil
		}
		return TurnStartResultDTO{}, followErr
	}

	if strings.TrimSpace(input.Provider) != "" && strings.TrimSpace(input.Model) != "" {
		if _, selectErr := client.SessionSelectModel(ctx, sessionID, strings.TrimSpace(input.Provider), strings.TrimSpace(input.Model), strings.TrimSpace(input.Effort)); selectErr != nil {
			return TurnStartResultDTO{}, selectErr
		}
	}
	if preset := strings.TrimSpace(input.PermissionPreset); preset != "" {
		if presetErr := client.PermissionPresetsSet(ctx, sessionID, preset); presetErr != nil {
			return TurnStartResultDTO{}, presetErr
		}
		client.MarkPermissionPreset(sessionID, preset)
	}

	beforeCursor := client.CurrentCursor(sessionID)
	if _, promptErr := client.SessionPrompt(ctx, sessionID, "queue", prompt); promptErr != nil {
		if dshweb.IsWriterHeld(promptErr) {
			client.MarkWriterHeld(sessionID, promptErr.Error())
			return TurnStartResultDTO{
				HomeID:     home.HomeID,
				ThreadID:   sessionID,
				TurnID:     turnID,
				State:      "external_active",
				Cursor:     client.CurrentCursor(sessionID),
				WriterHeld: true,
			}, nil
		}
		return TurnStartResultDTO{}, promptErr
	}
	client.MarkTurnStarted(sessionID, turnID)
	return TurnStartResultDTO{
		HomeID:     home.HomeID,
		ThreadID:   sessionID,
		TurnID:     turnID,
		State:      "running",
		Cursor:     beforeCursor,
		WriterHeld: false,
	}, nil
}

func (svc *Service) handleTurnSend(ctx context.Context, rawArgs json.RawMessage) (TurnStartResultDTO, error) {
	var input TurnSendInput
	if err := decodeStrictArgs(rawArgs, &input); err != nil {
		return TurnStartResultDTO{}, err
	}
	threadID := strings.TrimSpace(input.ThreadID)
	prompt := strings.TrimSpace(input.Prompt)
	if threadID == "" {
		return TurnStartResultDTO{}, errors.New("threadId is required")
	}
	if prompt == "" {
		return TurnStartResultDTO{}, errors.New("prompt is required")
	}
	home, err := svc.resolveHome(ctx, input.HomeID)
	if err != nil {
		return TurnStartResultDTO{}, err
	}
	client, err := svc.acquireWebClient(ctx, home.Dir)
	if err != nil {
		return TurnStartResultDTO{}, err
	}

	nextTurnNumber := 1
	if detail, readErr := svc.sessionStore.ReadSession(home.Dir, threadID, 0, 1); readErr == nil {
		nextTurnNumber = detail.TotalTurns + 1
	}
	turnID := fmt.Sprintf("turn-%d", nextTurnNumber)

	if followErr := client.EnsureSessionFollow(ctx, threadID); followErr != nil {
		if dshweb.IsWriterHeld(followErr) {
			return TurnStartResultDTO{
				HomeID:     home.HomeID,
				ThreadID:   threadID,
				TurnID:     turnID,
				State:      "external_active",
				Cursor:     client.CurrentCursor(threadID),
				WriterHeld: true,
			}, nil
		}
		return TurnStartResultDTO{}, followErr
	}

	if strings.TrimSpace(input.Provider) != "" && strings.TrimSpace(input.Model) != "" {
		if _, selectErr := client.SessionSelectModel(ctx, threadID, strings.TrimSpace(input.Provider), strings.TrimSpace(input.Model), strings.TrimSpace(input.Effort)); selectErr != nil {
			return TurnStartResultDTO{}, selectErr
		}
	}
	if preset := strings.TrimSpace(input.PermissionPreset); preset != "" {
		if presetErr := client.PermissionPresetsSet(ctx, threadID, preset); presetErr != nil {
			return TurnStartResultDTO{}, presetErr
		}
		client.MarkPermissionPreset(threadID, preset)
	}

	beforeCursor := client.CurrentCursor(threadID)
	if _, promptErr := client.SessionPrompt(ctx, threadID, "queue", prompt); promptErr != nil {
		if dshweb.IsWriterHeld(promptErr) {
			client.MarkWriterHeld(threadID, promptErr.Error())
			return TurnStartResultDTO{
				HomeID:     home.HomeID,
				ThreadID:   threadID,
				TurnID:     turnID,
				State:      "external_active",
				Cursor:     client.CurrentCursor(threadID),
				WriterHeld: true,
			}, nil
		}
		return TurnStartResultDTO{}, promptErr
	}
	client.MarkTurnStarted(threadID, turnID)
	return TurnStartResultDTO{
		HomeID:     home.HomeID,
		ThreadID:   threadID,
		TurnID:     turnID,
		State:      "running",
		Cursor:     beforeCursor,
		WriterHeld: false,
	}, nil
}

func (svc *Service) handleTurnSteer(ctx context.Context, rawArgs json.RawMessage) (TurnSteerResultDTO, error) {
	var input TurnSteerInput
	if err := decodeStrictArgs(rawArgs, &input); err != nil {
		return TurnSteerResultDTO{}, err
	}
	threadID := strings.TrimSpace(input.ThreadID)
	prompt := strings.TrimSpace(input.Prompt)
	if threadID == "" {
		return TurnSteerResultDTO{}, errors.New("threadId is required")
	}
	if prompt == "" {
		return TurnSteerResultDTO{}, errors.New("prompt is required")
	}
	home, err := svc.resolveHome(ctx, input.HomeID)
	if err != nil {
		return TurnSteerResultDTO{}, err
	}
	client, err := svc.acquireWebClient(ctx, home.Dir)
	if err != nil {
		return TurnSteerResultDTO{}, err
	}
	resp, err := client.SessionPrompt(ctx, threadID, "steer", prompt)
	if err != nil {
		if dshweb.IsWriterHeld(err) {
			client.MarkWriterHeld(threadID, err.Error())
		}
		return TurnSteerResultDTO{}, err
	}
	turnID := strings.TrimSpace(input.TurnID)
	if turnID == "" {
		turnID = client.Poll(threadID, 0).TurnID
	}
	if turnID == "" {
		turnID = "turn-active"
	}
	return TurnSteerResultDTO{
		HomeID:   home.HomeID,
		ThreadID: threadID,
		TurnID:   turnID,
		Accepted: resp.Accepted,
	}, nil
}

func (svc *Service) handleTurnCancel(ctx context.Context, rawArgs json.RawMessage) (TurnCancelResultDTO, error) {
	var input TurnCancelInput
	if err := decodeStrictArgs(rawArgs, &input); err != nil {
		return TurnCancelResultDTO{}, err
	}
	threadID := strings.TrimSpace(input.ThreadID)
	if threadID == "" {
		return TurnCancelResultDTO{}, errors.New("threadId is required")
	}
	home, err := svc.resolveHome(ctx, input.HomeID)
	if err != nil {
		return TurnCancelResultDTO{}, err
	}
	client, err := svc.acquireWebClient(ctx, home.Dir)
	if err != nil {
		return TurnCancelResultDTO{}, err
	}
	resp, err := client.SessionCancel(ctx, threadID)
	if err != nil {
		return TurnCancelResultDTO{}, err
	}
	turnID := strings.TrimSpace(input.TurnID)
	if turnID == "" {
		turnID = client.Poll(threadID, 0).TurnID
	}
	return TurnCancelResultDTO{
		HomeID:    home.HomeID,
		ThreadID:  threadID,
		TurnID:    turnID,
		Cancelled: resp.Accepted,
	}, nil
}

func (svc *Service) handleApprovalRespond(ctx context.Context, rawArgs json.RawMessage) (ApprovalRespondResultDTO, error) {
	var input ApprovalRespondInput
	if err := decodeStrictArgs(rawArgs, &input); err != nil {
		return ApprovalRespondResultDTO{}, err
	}
	threadID := strings.TrimSpace(input.ThreadID)
	approvalID := strings.TrimSpace(input.ApprovalID)
	decision := strings.TrimSpace(input.Decision)
	if threadID == "" || approvalID == "" || decision == "" {
		return ApprovalRespondResultDTO{}, errors.New("threadId, approvalId, and decision are required")
	}
	switch decision {
	case "allowed-once", "rejected", "cancelled", "submit":
	default:
		return ApprovalRespondResultDTO{}, fmt.Errorf("unsupported approval decision: %s", decision)
	}
	home, err := svc.resolveHome(ctx, input.HomeID)
	if err != nil {
		return ApprovalRespondResultDTO{}, err
	}
	client, err := svc.acquireWebClient(ctx, home.Dir)
	if err != nil {
		return ApprovalRespondResultDTO{}, err
	}
	answers := make([]dshweb.QuestionAnswer, 0, len(input.Answers))
	for _, ans := range input.Answers {
		answers = append(answers, dshweb.QuestionAnswer{
			ID:       ans.ID,
			Selected: ans.Selected,
			Custom:   ans.Custom,
		})
	}
	if err := client.RespondApproval(ctx, threadID, approvalID, decision, answers); err != nil {
		return ApprovalRespondResultDTO{}, err
	}
	return ApprovalRespondResultDTO{
		HomeID:     home.HomeID,
		ThreadID:   threadID,
		ApprovalID: approvalID,
		Decision:   decision,
		Resolved:   true,
	}, nil
}

func (svc *Service) handleThreadManage(ctx context.Context, rawArgs json.RawMessage) (ThreadManageResultDTO, error) {
	var input ThreadManageInput
	if err := decodeStrictArgs(rawArgs, &input); err != nil {
		return ThreadManageResultDTO{}, err
	}
	threadID := strings.TrimSpace(input.ThreadID)
	action := strings.TrimSpace(input.Action)
	if threadID == "" || action == "" {
		return ThreadManageResultDTO{}, errors.New("threadId and action are required")
	}
	home, err := svc.resolveHome(ctx, input.HomeID)
	if err != nil {
		return ThreadManageResultDTO{}, err
	}
	client, err := svc.acquireWebClient(ctx, home.Dir)
	if err != nil {
		return ThreadManageResultDTO{}, err
	}
	result := ThreadManageResultDTO{
		HomeID:   home.HomeID,
		ThreadID: threadID,
		Action:   action,
	}
	switch action {
	case "rename":
		title := strings.TrimSpace(input.Title)
		if title == "" {
			return ThreadManageResultDTO{}, errors.New("title is required for rename action")
		}
		renamed, renameErr := client.SessionRename(ctx, threadID, title)
		if renameErr != nil {
			return ThreadManageResultDTO{}, renameErr
		}
		if strings.TrimSpace(renamed.Title) != "" {
			result.Title = strings.TrimSpace(renamed.Title)
		} else {
			result.Title = title
		}
	case "fork":
		forked, forkErr := client.SessionFork(ctx, threadID)
		if forkErr != nil {
			return ThreadManageResultDTO{}, forkErr
		}
		result.NewThreadID = strings.TrimSpace(forked.SessionID)
	case "archive":
		if archiveErr := client.WorkspaceArchiveSession(ctx, threadID); archiveErr != nil {
			return ThreadManageResultDTO{}, archiveErr
		}
		flag := true
		result.Archived = &flag
	case "unarchive":
		if unarchiveErr := client.WorkspaceUnarchiveSession(ctx, threadID); unarchiveErr != nil {
			return ThreadManageResultDTO{}, unarchiveErr
		}
		flag := false
		result.Archived = &flag
	case "pin":
		if pinErr := client.WorkspacePinSession(ctx, threadID); pinErr != nil {
			return ThreadManageResultDTO{}, pinErr
		}
		flag := true
		result.Pinned = &flag
	case "unpin":
		if unpinErr := client.WorkspaceUnpinSession(ctx, threadID); unpinErr != nil {
			return ThreadManageResultDTO{}, unpinErr
		}
		flag := false
		result.Pinned = &flag
	default:
		return ThreadManageResultDTO{}, fmt.Errorf("unsupported thread manage action: %s", action)
	}
	return result, nil
}

func (svc *Service) handleAuthLoginStart(ctx context.Context, rawArgs json.RawMessage) (AuthLoginStateDTO, error) {
	var input AuthLoginStartInput
	if err := decodeStrictArgs(rawArgs, &input); err != nil {
		return AuthLoginStateDTO{}, err
	}
	home, err := svc.resolveHome(ctx, input.HomeID)
	if err != nil {
		return AuthLoginStateDTO{}, err
	}
	client, err := svc.acquireWebClient(ctx, home.Dir)
	if err != nil {
		return AuthLoginStateDTO{}, err
	}
	stateResp, err := client.AccountStartSignIn(ctx)
	if err != nil {
		return AuthLoginStateDTO{}, err
	}
	if stateResp.Attempt != nil && strings.TrimSpace(stateResp.Attempt.AuthorizeURL) == "" && mapAttemptPhaseToState(stateResp.Attempt.Phase) == "pending" {
	pollLoop:
		for attempt := 0; attempt < 10; attempt++ {
			select {
			case <-ctx.Done():
				break pollLoop
			case <-time.After(150 * time.Millisecond):
			}
			polled, pollErr := client.AccountGetState(ctx)
			if pollErr != nil {
				break pollLoop
			}
			stateResp = polled
			if stateResp.Attempt == nil || strings.TrimSpace(stateResp.Attempt.AuthorizeURL) != "" || mapAttemptPhaseToState(stateResp.Attempt.Phase) != "pending" {
				break pollLoop
			}
		}
	}

	var dto AuthLoginStateDTO
	if stateResp.Attempt != nil {
		dto = mapSignInAttempt(home.HomeID, stateResp.Attempt)
	} else if stateResp.Status == "credential-stored" {
		dto = AuthLoginStateDTO{
			LoginID: "account-session",
			HomeID:  home.HomeID,
			State:   "completed",
			Phase:   "succeeded",
		}
	} else {
		return AuthLoginStateDTO{}, errors.New("DeepSeek account sign-in did not start an attempt")
	}
	svc.recordLoginState(dto)
	return dto, nil
}

func (svc *Service) handleAuthLoginStatus(ctx context.Context, rawArgs json.RawMessage) (AuthLoginStateDTO, error) {
	var input AuthLoginStatusInput
	if err := decodeStrictArgs(rawArgs, &input); err != nil {
		return AuthLoginStateDTO{}, err
	}
	requestedHomeID := strings.TrimSpace(input.HomeID)
	loginID := strings.TrimSpace(input.LoginID)
	if requestedHomeID == "" && loginID != "" {
		if mappedHome, exists := svc.lookupHomeByLoginID(loginID); exists {
			requestedHomeID = mappedHome
		}
	}
	home, err := svc.resolveHome(ctx, requestedHomeID)
	if err != nil {
		return AuthLoginStateDTO{}, err
	}
	stored, hasStored := svc.getStoredLogin(home.HomeID)

	client, hasLive := svc.webManager.GetExisting(home.Dir)
	if !hasLive && (hasStored || loginID != "") {
		if acquired, acqErr := svc.webManager.Acquire(ctx, home.Dir); acqErr == nil && acquired != nil {
			client = acquired
			hasLive = true
		}
	}

	if hasLive && client != nil {
		stateResp, stateErr := client.AccountGetState(ctx)
		if stateErr == nil {
			if stateResp.Attempt != nil {
				dto := mapSignInAttempt(home.HomeID, stateResp.Attempt)
				svc.recordLoginState(dto)
				return dto, nil
			}
			if stateResp.Status == "credential-stored" {
				resolvedID := loginID
				if resolvedID == "" && hasStored {
					resolvedID = stored.LoginID
				}
				if resolvedID == "" {
					resolvedID = "account-session"
				}
				dto := AuthLoginStateDTO{
					LoginID: resolvedID,
					HomeID:  home.HomeID,
					State:   "completed",
					Phase:   "succeeded",
				}
				svc.recordLoginState(dto)
				return dto, nil
			}
			if hasStored && stored.State == "pending" {
				stored.State = "cancelled"
				svc.recordLoginState(stored)
				return stored, nil
			}
		}
	}

	if hasStored {
		return stored, nil
	}
	if home.Credentials.AccountGrantConfigured {
		resolvedID := loginID
		if resolvedID == "" {
			resolvedID = "account-session"
		}
		return AuthLoginStateDTO{
			LoginID: resolvedID,
			HomeID:  home.HomeID,
			State:   "completed",
			Phase:   "succeeded",
		}, nil
	}
	return AuthLoginStateDTO{}, errors.New("no active DeepSeek account sign-in attempt")
}

func (svc *Service) handleAuthLoginCancel(ctx context.Context, rawArgs json.RawMessage) (AuthLoginCancelResultDTO, error) {
	var input AuthLoginCancelInput
	if err := decodeStrictArgs(rawArgs, &input); err != nil {
		return AuthLoginCancelResultDTO{}, err
	}
	loginID := strings.TrimSpace(input.LoginID)
	if loginID == "" {
		return AuthLoginCancelResultDTO{}, errors.New("loginId is required")
	}
	requestedHomeID := strings.TrimSpace(input.HomeID)
	if requestedHomeID == "" {
		if mappedHome, exists := svc.lookupHomeByLoginID(loginID); exists {
			requestedHomeID = mappedHome
		}
	}
	home, err := svc.resolveHome(ctx, requestedHomeID)
	if err != nil {
		return AuthLoginCancelResultDTO{}, err
	}
	client, err := svc.acquireWebClient(ctx, home.Dir)
	if err != nil {
		return AuthLoginCancelResultDTO{}, err
	}
	if _, cancelErr := client.AccountCancelSignIn(ctx, loginID); cancelErr != nil {
		return AuthLoginCancelResultDTO{}, cancelErr
	}
	svc.recordLoginState(AuthLoginStateDTO{
		LoginID: loginID,
		HomeID:  home.HomeID,
		State:   "cancelled",
		Phase:   "cancelled",
	})
	return AuthLoginCancelResultDTO{
		HomeID:    home.HomeID,
		LoginID:   loginID,
		Cancelled: true,
	}, nil
}

func (svc *Service) handleTaskStatus(ctx context.Context, rawArgs json.RawMessage) (TaskStatusDTO, error) {
	var input TaskStatusInput
	if err := decodeStrictArgs(rawArgs, &input); err != nil {
		return TaskStatusDTO{}, err
	}
	threadID := strings.TrimSpace(input.ThreadID)
	if threadID == "" {
		return TaskStatusDTO{}, errors.New("threadId is required")
	}
	home, err := svc.resolveHome(ctx, input.HomeID)
	if err != nil {
		return TaskStatusDTO{}, err
	}

	detail, readErr := svc.sessionStore.ReadSession(home.Dir, threadID, 0, 100)
	liveClient, hasLive := svc.webManager.GetExisting(home.Dir)
	var snap dshweb.FollowSnapshot
	hasSnap := false
	if hasLive && liveClient != nil {
		snap = liveClient.Poll(threadID, 0)
		hasSnap = snap.Cursor > 0 || snap.State != "idle" || snap.WriterHeld || len(snap.PendingApprovals) > 0
	}
	if readErr != nil && !hasSnap {
		return TaskStatusDTO{}, readErr
	}

	dto := TaskStatusDTO{
		HomeID:   home.HomeID,
		ThreadID: threadID,
		TurnID:   strings.TrimSpace(input.TurnID),
		State:    "idle",
	}
	if readErr == nil {
		dto.TokensUsed = detail.Summary.TokensUsed
		if len(detail.Turns) > 0 {
			targetTurn := detail.Turns[len(detail.Turns)-1]
			if dto.TurnID != "" {
				found := false
				for _, turn := range detail.Turns {
					if turn.ID == dto.TurnID {
						targetTurn = turn
						found = true
						break
					}
				}
				for offset := len(detail.Turns); !found && detail.HasMore && offset < detail.TotalTurns; offset += 100 {
					older, olderErr := svc.sessionStore.ReadSession(home.Dir, threadID, offset, 100)
					if olderErr != nil || len(older.Turns) == 0 {
						break
					}
					for _, turn := range older.Turns {
						if turn.ID == dto.TurnID {
							targetTurn = turn
							found = true
							break
						}
					}
					if !older.HasMore {
						break
					}
				}
			} else {
				dto.TurnID = targetTurn.ID
			}
			dto.State = normalizeTurnState(targetTurn.Status)
			for idx := len(targetTurn.Items) - 1; idx >= 0; idx-- {
				item := targetTurn.Items[idx]
				if dto.Answer == "" && item.Type == "agent_message" && strings.TrimSpace(item.Text) != "" {
					dto.Answer = item.Text
				}
				if dto.Error == "" && item.Type == "error" && strings.TrimSpace(item.Text) != "" {
					dto.Error = item.Text
				}
			}
		}
	}
	if hasSnap {
		dto.PendingApprovalsCount = len(snap.PendingApprovals)
		dto.WriterHeld = snap.WriterHeld
		if snap.TokensUsed > dto.TokensUsed {
			dto.TokensUsed = snap.TokensUsed
		}
		if snap.TurnID != "" && dto.TurnID == "" {
			dto.TurnID = snap.TurnID
		}
		if snap.WriterHeld {
			dto.State = "external_active"
		} else if snap.State != "" && snap.State != "idle" {
			dto.State = normalizeTurnState(snap.State)
		}
		if strings.TrimSpace(snap.LastAnswer) != "" {
			dto.Answer = snap.LastAnswer
		}
		if strings.TrimSpace(snap.LastError) != "" {
			dto.Error = snap.LastError
		}
	}
	if len(dto.Answer) > 16384 {
		dto.Answer = shrinkText(dto.Answer, 16384)
	}
	return dto, nil
}

func (svc *Service) recordLoginState(state AuthLoginStateDTO) {
	svc.loginMu.Lock()
	defer svc.loginMu.Unlock()
	svc.loginByHome[state.HomeID] = state
	if state.LoginID != "" {
		svc.homeByLoginID[state.LoginID] = state.HomeID
	}
}

func (svc *Service) getStoredLogin(homeID string) (AuthLoginStateDTO, bool) {
	svc.loginMu.Lock()
	defer svc.loginMu.Unlock()
	state, exists := svc.loginByHome[homeID]
	return state, exists
}

func (svc *Service) lookupHomeByLoginID(loginID string) (string, bool) {
	svc.loginMu.Lock()
	defer svc.loginMu.Unlock()
	homeID, exists := svc.homeByLoginID[loginID]
	return homeID, exists
}

func convertLocalStats(stats usage.LocalStats) LocalUsageStatsDTO {
	daily := make([]DailyUsagePointDTO, 0, len(stats.Daily))
	for _, point := range stats.Daily {
		daily = append(daily, DailyUsagePointDTO{
			Date:             point.Date,
			Tokens:           point.Tokens,
			InputTokens:      point.InputTokens,
			OutputTokens:     point.OutputTokens,
			CacheReadTokens:  point.CacheReadTokens,
			CacheWriteTokens: point.CacheWriteTokens,
			ReasoningTokens:  point.ReasoningTokens,
		})
	}
	return LocalUsageStatsDTO{
		TotalThreads:     stats.TotalThreads,
		ActiveThreads:    stats.ActiveThreads,
		TotalTokens:      stats.TotalTokens,
		InputTokens:      stats.InputTokens,
		OutputTokens:     stats.OutputTokens,
		CacheReadTokens:  stats.CacheReadTokens,
		CacheWriteTokens: stats.CacheWriteTokens,
		ReasoningTokens:  stats.ReasoningTokens,
		PeakDayTokens:    stats.PeakDayTokens,
		Daily:            daily,
	}
}

func convertWallets(raw []dshweb.AccountWalletWire) []WalletBalanceDTO {
	if len(raw) == 0 {
		return nil
	}
	out := make([]WalletBalanceDTO, 0, len(raw))
	for _, wallet := range raw {
		currency := strings.TrimSpace(wallet.Currency)
		balance := strings.TrimSpace(wallet.Balance)
		if currency == "" || balance == "" {
			continue
		}
		out = append(out, WalletBalanceDTO{
			Currency: currency,
			Balance:  balance,
		})
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func convertThreadSummary(summary sessions.SessionSummary) ThreadSummaryDTO {
	status := summary.Status
	if status != "idle" && status != "running" && status != "external_active" && status != "error" {
		status = "idle"
	}
	return ThreadSummaryDTO{
		ID:              summary.ID,
		Title:           summary.Title,
		Preview:         summary.Preview,
		Cwd:             summary.Cwd,
		WorkspaceID:     summary.WorkspaceID,
		Provider:        summary.Provider,
		Model:           summary.Model,
		ReasoningEffort: summary.ReasoningEffort,
		CreatedAt:       summary.CreatedAt,
		UpdatedAt:       summary.UpdatedAt,
		Archived:        summary.Archived,
		Pinned:          summary.Pinned,
		TokensUsed:      summary.TokensUsed,
		Status:          status,
		WriterHeld:      false,
		Origin:          summary.Origin,
		ParentSessionID: summary.ParentSessionID,
	}
}

func convertTurn(turn sessions.Turn) ThreadTurnDTO {
	items := make([]ThreadItemDTO, 0, len(turn.Items))
	for _, item := range turn.Items {
		items = append(items, ThreadItemDTO{
			ID:        item.ID,
			Type:      item.Type,
			Text:      item.Text,
			Summary:   item.Summary,
			CallID:    item.CallID,
			ToolName:  item.ToolName,
			Arguments: item.Arguments,
			Output:    item.Output,
			IsError:   item.IsError,
			Status:    item.Status,
		})
	}
	var usageDTO *TokenUsageDTO
	if turn.Usage != nil {
		usageDTO = &TokenUsageDTO{
			InputTokens:      turn.Usage.InputTokens,
			OutputTokens:     turn.Usage.OutputTokens,
			CacheReadTokens:  turn.Usage.CacheReadTokens,
			CacheWriteTokens: turn.Usage.CacheWriteTokens,
			ReasoningTokens:  turn.Usage.ReasoningTokens,
			TotalTokens:      turn.Usage.TotalTokens,
		}
	}
	return ThreadTurnDTO{
		ID:          turn.ID,
		Index:       turn.Index,
		TurnNumber:  turn.TurnNumber,
		Status:      normalizeTurnState(turn.Status),
		Provider:    turn.Provider,
		Model:       turn.Model,
		StartedAt:   turn.StartedAt,
		CompletedAt: turn.CompletedAt,
		Items:       items,
		Usage:       usageDTO,
	}
}

func convertPendingApprovals(list []dshweb.PendingInteraction) []PendingApprovalDTO {
	out := make([]PendingApprovalDTO, 0, len(list))
	for _, item := range list {
		out = append(out, convertPendingApproval(item))
	}
	return out
}

func convertPendingApproval(item dshweb.PendingInteraction) PendingApprovalDTO {
	var questions []UserQuestionDTO
	if len(item.Questions) > 0 {
		questions = make([]UserQuestionDTO, 0, len(item.Questions))
		for _, rawQ := range item.Questions {
			var opts []QuestionOptionDTO
			if len(rawQ.Options) > 0 {
				opts = make([]QuestionOptionDTO, 0, len(rawQ.Options))
				for _, opt := range rawQ.Options {
					opts = append(opts, QuestionOptionDTO{
						Label:       opt.Label,
						Description: opt.Description,
					})
				}
			}
			questions = append(questions, UserQuestionDTO{
				ID:           rawQ.ID,
				Header:       rawQ.Header,
				Question:     rawQ.Question,
				Detail:       rawQ.Detail,
				MultiSelect:  rawQ.MultiSelect,
				Options:      opts,
				IntentKind:   rawQ.IntentKind,
				ApproveLabel: rawQ.ApproveLabel,
				RejectLabel:  rawQ.RejectLabel,
			})
		}
	}
	return PendingApprovalDTO{
		ApprovalID: item.ApprovalID,
		ThreadID:   item.ThreadID,
		TurnID:     item.TurnID,
		Kind:       item.Kind,
		Title:      item.Title,
		Summary:    item.Summary,
		ToolName:   item.ToolName,
		CallID:     item.CallID,
		Reason:     item.Reason,
		Questions:  questions,
		CreatedAt:  item.CreatedAt,
	}
}

func convertPollEvents(events []dshweb.FollowEvent) []PollEventDTO {
	out := make([]PollEventDTO, 0, len(events))
	for _, event := range events {
		dto := PollEventDTO{
			Cursor:    event.Cursor,
			Type:      event.Type,
			ItemID:    event.ItemID,
			TurnID:    event.TurnID,
			Text:      event.Text,
			Error:     event.Error,
			Timestamp: event.Timestamp,
		}
		if event.Item != nil {
			dto.Item = &ThreadItemDTO{
				ID:        event.Item.ID,
				Type:      event.Item.Type,
				Text:      event.Item.Text,
				Summary:   event.Item.Summary,
				CallID:    event.Item.CallID,
				ToolName:  event.Item.ToolName,
				Arguments: event.Item.Arguments,
				Output:    event.Item.Output,
				IsError:   event.Item.IsError,
				Status:    event.Item.Status,
			}
		}
		if event.Usage != nil {
			dto.Usage = &TokenUsageDTO{
				InputTokens:      event.Usage.InputTokens,
				OutputTokens:     event.Usage.OutputTokens,
				CacheReadTokens:  event.Usage.CacheReadTokens,
				CacheWriteTokens: event.Usage.CacheWriteTokens,
				ReasoningTokens:  event.Usage.ReasoningTokens,
				TotalTokens:      event.Usage.TotalTokens,
			}
		}
		if event.Approval != nil {
			converted := convertPendingApproval(*event.Approval)
			dto.Approval = &converted
		}
		out = append(out, dto)
	}
	return out
}

func normalizeAccountCredentialStatus(raw string) string {
	switch strings.TrimSpace(raw) {
	case "signed-out", "credential-stored", "unavailable":
		return strings.TrimSpace(raw)
	default:
		return ""
	}
}

func mapAttemptPhaseToState(phase string) string {
	switch strings.ToLower(strings.TrimSpace(phase)) {
	case "initializing", "waiting-browser", "exchanging", "committing":
		return "pending"
	case "succeeded":
		return "completed"
	case "cancelled":
		return "cancelled"
	case "expired", "failed":
		return "failed"
	default:
		return "failed"
	}
}

func mapSignInAttempt(homeID string, attempt *dshweb.SignInAttemptWire) AuthLoginStateDTO {
	state := mapAttemptPhaseToState(attempt.Phase)
	errMsg := ""
	if state == "failed" {
		if attempt.ErrorCode != "" {
			errMsg = "Sign-in failed (" + attempt.ErrorCode + ")"
		} else if attempt.Phase == "expired" {
			errMsg = "Sign-in attempt expired"
		} else {
			errMsg = "Sign-in failed"
		}
	}
	return AuthLoginStateDTO{
		LoginID:      attempt.ID,
		HomeID:       homeID,
		State:        state,
		Phase:        attempt.Phase,
		AuthorizeURL: sanitizeExternalHTTPSURL(attempt.AuthorizeURL),
		ExpiresAt:    attempt.ExpiresAt,
		ErrorCode:    attempt.ErrorCode,
		Error:        errMsg,
	}
}

func sanitizeExternalHTTPSURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	for _, ch := range trimmed {
		if ch < 0x20 || ch == 0x7f {
			return ""
		}
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || !strings.EqualFold(parsed.Scheme, "https") || parsed.Host == "" || parsed.User != nil {
		return ""
	}
	parsed.Scheme = "https"
	return parsed.String()
}

func normalizeTurnState(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "running":
		return "running"
	case "completed":
		return "completed"
	case "error", "failed":
		return "failed"
	case "interrupted", "aborted":
		return "interrupted"
	case "external_active":
		return "external_active"
	default:
		return "idle"
	}
}

func derefString(ptr *string) string {
	if ptr == nil {
		return ""
	}
	return strings.TrimSpace(*ptr)
}

func maxInt(left int, right int) int {
	if left > right {
		return left
	}
	return right
}

func boundThreadReadDTO(dto ThreadReadDTO) ThreadReadDTO {
	if encodedSize(dto) <= maxPayloadBytes {
		return dto
	}
	shrinkTurns(&dto, 2048, 1024, 512)
	if encodedSize(dto) <= maxPayloadBytes {
		return dto
	}
	for len(dto.Turns) > 1 && encodedSize(dto) > maxPayloadBytes {
		dto.Turns = dto.Turns[1:]
		dto.HasMore = true
	}
	if encodedSize(dto) <= maxPayloadBytes {
		return dto
	}
	shrinkTurns(&dto, 512, 256, 128)
	for idx := range dto.PendingApprovals {
		dto.PendingApprovals[idx].Summary = shrinkText(dto.PendingApprovals[idx].Summary, 512)
	}
	if encodedSize(dto) <= maxPayloadBytes || len(dto.Turns) == 0 {
		return dto
	}
	items := dto.Turns[0].Items
	for len(items) > 2 && encodedSize(dto) > maxPayloadBytes {
		dropCount := maxInt(1, len(items)/4)
		if len(items)-dropCount < 2 {
			dropCount = len(items) - 2
		}
		trimmed := make([]ThreadItemDTO, 0, len(items)-dropCount)
		trimmed = append(trimmed, items[0])
		trimmed = append(trimmed, items[1+dropCount:]...)
		items = trimmed
		dto.Turns[0].Items = items
		dto.HasMore = true
	}
	if encodedSize(dto) > maxPayloadBytes {
		shrinkTurns(&dto, 256, 128, 0)
	}
	return dto
}

func shrinkTurns(dto *ThreadReadDTO, textLimit int, detailLimit int, argsLimit int) {
	for turnIdx := range dto.Turns {
		for itemIdx := range dto.Turns[turnIdx].Items {
			item := &dto.Turns[turnIdx].Items[itemIdx]
			item.Text = shrinkText(item.Text, textLimit)
			item.Summary = shrinkText(item.Summary, detailLimit)
			item.Output = shrinkText(item.Output, detailLimit)
			if argsLimit <= 0 {
				item.Arguments = ""
			} else {
				item.Arguments = shrinkText(item.Arguments, argsLimit)
			}
		}
	}
}

func boundTurnPollDTO(dto TurnPollDTO) TurnPollDTO {
	if encodedSize(dto) <= maxPayloadBytes {
		return dto
	}
	for len(dto.Events) > 1 && encodedSize(dto) > maxPayloadBytes {
		dto.Events = dto.Events[:len(dto.Events)-1]
		dto.Truncated = true
	}
	if len(dto.Events) > 0 && dto.Truncated {
		dto.Cursor = dto.Events[len(dto.Events)-1].Cursor
	}
	if encodedSize(dto) > maxPayloadBytes && len(dto.Events) == 1 {
		dto.Events[0].Text = shrinkText(dto.Events[0].Text, 4096)
		if dto.Events[0].Item != nil {
			dto.Events[0].Item.Text = shrinkText(dto.Events[0].Item.Text, 2048)
			dto.Events[0].Item.Output = shrinkText(dto.Events[0].Item.Output, 2048)
			dto.Events[0].Item.Arguments = shrinkText(dto.Events[0].Item.Arguments, 512)
		}
		dto.Truncated = true
	}
	if encodedSize(dto) > maxPayloadBytes {
		for idx := range dto.PendingApprovals {
			dto.PendingApprovals[idx].Summary = shrinkText(dto.PendingApprovals[idx].Summary, 512)
		}
	}
	return dto
}

func encodedSize(value any) int {
	raw, err := json.Marshal(value)
	if err != nil {
		return 0
	}
	return len(raw)
}

func shrinkText(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	cut := limit
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut] + "\n...[truncated]"
}
