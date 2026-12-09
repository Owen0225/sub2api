package service

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type compositeRankAccountRepo struct {
	AccountRepository
	accounts []Account
}

func (r *compositeRankAccountRepo) GetByID(_ context.Context, id int64) (*Account, error) {
	for idx := range r.accounts {
		if r.accounts[idx].ID == id {
			copied := r.accounts[idx]
			return &copied, nil
		}
	}
	return nil, nil
}

func (r *compositeRankAccountRepo) ListSchedulableByGroupIDAndPlatforms(_ context.Context, groupID int64, platforms []string) ([]Account, error) {
	result := make([]Account, 0, len(r.accounts))
	for _, acc := range r.accounts {
		if !acc.IsSchedulable() {
			continue
		}
		platformMatched := false
		for _, platform := range platforms {
			if acc.Platform == platform {
				platformMatched = true
				break
			}
		}
		if !platformMatched {
			continue
		}
		for _, id := range acc.GroupIDs {
			if id == groupID {
				result = append(result, acc)
				break
			}
		}
	}
	return result, nil
}

func (r *compositeRankAccountRepo) ListSchedulableByGroupIDAndPlatform(_ context.Context, groupID int64, platform string) ([]Account, error) {
	return r.ListSchedulableByGroupIDAndPlatforms(context.Background(), groupID, []string{platform})
}

type compositeRankGroupRepo struct {
	GroupRepository
	group *Group
}

func (r *compositeRankGroupRepo) GetByID(context.Context, int64) (*Group, error) {
	return r.group, nil
}

func (r *compositeRankGroupRepo) GetByIDLite(context.Context, int64) (*Group, error) {
	return r.group, nil
}

type compositeRankConcurrencyCache struct {
	ConcurrencyCache
	loads map[int64]int
}

func (c *compositeRankConcurrencyCache) AcquireAccountSlot(_ context.Context, accountID int64, maxConcurrency int, _ string) (bool, error) {
	if c.loads != nil && c.loads[accountID] >= maxConcurrency {
		return false, nil
	}
	return true, nil
}

func (c *compositeRankConcurrencyCache) ReleaseAccountSlot(context.Context, int64, string) error {
	return nil
}

func (c *compositeRankConcurrencyCache) GetAccountConcurrency(_ context.Context, accountID int64) (int, error) {
	if c.loads == nil {
		return 0, nil
	}
	return c.loads[accountID], nil
}

func (c *compositeRankConcurrencyCache) GetAccountConcurrencyBatch(_ context.Context, accountIDs []int64) (map[int64]int, error) {
	out := make(map[int64]int, len(accountIDs))
	for _, id := range accountIDs {
		if c.loads != nil {
			out[id] = c.loads[id]
		} else {
			out[id] = 0
		}
	}
	return out, nil
}

func (c *compositeRankConcurrencyCache) GetAccountsLoadBatch(_ context.Context, accounts []AccountWithConcurrency) (map[int64]*AccountLoadInfo, error) {
	out := make(map[int64]*AccountLoadInfo, len(accounts))
	for _, acc := range accounts {
		current := 0
		if c.loads != nil {
			current = c.loads[acc.ID]
		}
		loadRate := 0
		if acc.MaxConcurrency > 0 {
			loadRate = current * 100 / acc.MaxConcurrency
		}
		out[acc.ID] = &AccountLoadInfo{
			AccountID:          acc.ID,
			CurrentConcurrency: current,
			LoadRate:           loadRate,
		}
	}
	return out, nil
}

func (c *compositeRankConcurrencyCache) GetAccountWaitingCount(context.Context, int64) (int, error) {
	return 0, nil
}

func (c *compositeRankConcurrencyCache) IncrementAccountWaitCount(context.Context, int64, int) (bool, error) {
	return true, nil
}

func (c *compositeRankConcurrencyCache) DecrementAccountWaitCount(context.Context, int64) error {
	return nil
}

func TestCompositePoolPlatformRankOrdering(t *testing.T) {
	poolCtx := WithCompositeRouteDecision(context.Background(), CompositeRouteDecision{
		Matched:               true,
		Source:                CompositeRouteSourceAccountPool,
		PublicModel:           "glm-5.3",
		CandidatePlatforms:    []string{PlatformAnthropic, PlatformOpenCodeGo, PlatformZhipu},
		RequiredClaimStrength: CompositeClaimExplicit,
	})
	require.Equal(t, 0, compositePoolPlatformRank(poolCtx, "glm-5.3", PlatformZhipu))
	require.Equal(t, 1, compositePoolPlatformRank(poolCtx, "glm-5.3", PlatformOpenCodeGo))
	require.Equal(t, 2, compositePoolPlatformRank(poolCtx, "glm-5.3", PlatformAnthropic))

	kimiPoolCtx := WithCompositeRouteDecision(context.Background(), CompositeRouteDecision{
		Matched:               true,
		Source:                CompositeRouteSourceAccountPool,
		PublicModel:           "k3.1-pro",
		CandidatePlatforms:    []string{PlatformKimi, PlatformOpenCodeGo},
		RequiredClaimStrength: CompositeClaimExplicit,
	})
	require.Equal(t, 0, compositePoolPlatformRank(kimiPoolCtx, "k3.1-pro", PlatformKimi))
	require.Equal(t, 1, compositePoolPlatformRank(kimiPoolCtx, "k3.1-pro", PlatformOpenCodeGo))
	require.Equal(t, 2, compositePoolPlatformRank(kimiPoolCtx, "k3.1-pro", PlatformOpenAI))

	unknownCtx := WithCompositeCandidatePlatforms(context.Background(), []string{PlatformAnthropic, PlatformOpenCodeGo, PlatformZhipu})
	require.Equal(t, 0, compositePoolPlatformRank(unknownCtx, "shared-alias", PlatformZhipu))
	require.Equal(t, 0, compositePoolPlatformRank(unknownCtx, "shared-alias", PlatformOpenCodeGo))
	require.Equal(t, 0, compositePoolPlatformRank(unknownCtx, "shared-alias", PlatformAnthropic))

	pinnedCtx := WithResolvedTargetPlatform(poolCtx, PlatformOpenCodeGo)
	require.Equal(t, 0, compositePoolPlatformRank(pinnedCtx, "glm-5.3", PlatformAnthropic))
}

func TestGatewayServiceCompositePoolPrefersNativeThenOpenCodeGoThenOther(t *testing.T) {
	groupID := int64(7)
	group := &Group{ID: groupID, Platform: PlatformComposite, Status: StatusActive}
	accounts := []Account{
		{
			ID: 11, Name: "ollama-anthropic", Platform: PlatformAnthropic, Type: AccountTypeAPIKey,
			Status: StatusActive, Schedulable: true, Concurrency: 4, Priority: 1,
			Credentials: map[string]any{
				"api_key":       "k-anth",
				"base_url":      "https://ollama.local",
				"model_mapping": map[string]any{"glm-5.3": "glm-5.3"},
			},
			GroupIDs: []int64{groupID},
		},
		{
			ID: 39, Name: "opencode-go", Platform: PlatformOpenCodeGo, Type: AccountTypeAPIKey,
			Status: StatusActive, Schedulable: true, Concurrency: 4, Priority: 1,
			Credentials: map[string]any{
				"api_key":       "k-ocg",
				"base_url":      "https://opencode.local/v1",
				"model_mapping": map[string]any{"glm-5.3": "glm-5.3"},
			},
			GroupIDs: []int64{groupID},
		},
		{
			ID: 34, Name: "zhipu-native", Platform: PlatformZhipu, Type: AccountTypeAPIKey,
			Status: StatusActive, Schedulable: true, Concurrency: 4, Priority: 1,
			Credentials: map[string]any{
				"api_key":       "k-zhipu",
				"base_url":      "https://zhipu.local/v1",
				"model_mapping": map[string]any{"glm-5.3": "glm-5.3"},
			},
			GroupIDs: []int64{groupID},
		},
	}

	repo := &compositeRankAccountRepo{accounts: accounts}
	groupRepo := &compositeRankGroupRepo{group: group}
	cache := &compositeRankConcurrencyCache{loads: map[int64]int{34: 2, 39: 0, 11: 0}}
	cfg := &config.Config{}
	cfg.Gateway.Scheduling.LoadBatchEnabled = true
	svc := &GatewayService{
		accountRepo:        repo,
		groupRepo:          groupRepo,
		concurrencyService: NewConcurrencyService(cache),
		cfg:                cfg,
	}

	poolCtx := WithCompositeRouteDecision(context.Background(), CompositeRouteDecision{
		Matched:               true,
		Source:                CompositeRouteSourceAccountPool,
		PublicModel:           "glm-5.3",
		CandidatePlatforms:    []string{PlatformAnthropic, PlatformOpenCodeGo, PlatformZhipu},
		RequiredClaimStrength: CompositeClaimExplicit,
	})

	selection, err := svc.SelectAccountWithLoadAwareness(poolCtx, &groupID, "", "glm-5.3", nil, "", 0)
	require.NoError(t, err)
	require.Equal(t, int64(34), selection.Account.ID)
	selection.ReleaseFunc()

	cache.loads[34] = 4
	cache.loads[39] = 2
	selection, err = svc.SelectAccountWithLoadAwareness(poolCtx, &groupID, "", "glm-5.3", nil, "", 0)
	require.NoError(t, err)
	require.Equal(t, int64(39), selection.Account.ID)
	selection.ReleaseFunc()

	selection, err = svc.SelectAccountWithLoadAwareness(poolCtx, &groupID, "", "glm-5.3", map[int64]struct{}{34: {}, 39: {}}, "", 0)
	require.NoError(t, err)
	require.Equal(t, int64(11), selection.Account.ID)
	selection.ReleaseFunc()

	legacyAcc, err := svc.SelectAccountForModelWithExclusions(poolCtx, &groupID, "", "glm-5.3", nil)
	require.NoError(t, err)
	require.Equal(t, int64(34), legacyAcc.ID)

	legacyAcc, err = svc.SelectAccountForModelWithExclusions(poolCtx, &groupID, "", "glm-5.3", map[int64]struct{}{34: {}})
	require.NoError(t, err)
	require.Equal(t, int64(39), legacyAcc.ID)

	repo.accounts[0].Priority = 1
	repo.accounts[1].Priority = 2
	repo.accounts[2].Priority = 2
	cache.loads = map[int64]int{11: 0, 39: 0, 34: 0}
	selection, err = svc.SelectAccountWithLoadAwareness(poolCtx, &groupID, "", "glm-5.3", nil, "", 0)
	require.NoError(t, err)
	require.Equal(t, int64(11), selection.Account.ID)
	selection.ReleaseFunc()
}

func TestOpenAIGatewayCompositePoolPrefersKimiOverOpenCodeGoInLegacyAndAdvancedSchedulers(t *testing.T) {
	groupID := int64(7)
	accounts := []Account{
		{
			ID: 39, Name: "opencode-go", Platform: PlatformOpenCodeGo, Type: AccountTypeAPIKey,
			Status: StatusActive, Schedulable: true, Concurrency: 4, Priority: 1,
			Credentials: map[string]any{
				"api_key":       "k-ocg",
				"base_url":      "https://opencode.local/v1",
				"model_mapping": map[string]any{"k3.1-pro": "kimi-k3.1-pro"},
			},
			GroupIDs: []int64{groupID},
		},
		{
			ID: 60, Name: "kimi-native", Platform: PlatformKimi, Type: AccountTypeAPIKey,
			Status: StatusActive, Schedulable: true, Concurrency: 4, Priority: 1,
			Credentials: map[string]any{
				"api_key":       "k-kimi",
				"base_url":      "https://kimi.local/v1",
				"model_mapping": map[string]any{"k3.1-pro": "kimi-k3.1-pro"},
			},
			GroupIDs: []int64{groupID},
		},
	}

	repo := &compositeRankAccountRepo{accounts: accounts}
	cache := &compositeRankConcurrencyCache{loads: map[int64]int{60: 2, 39: 0}}
	cfg := &config.Config{}
	cfg.Gateway.Scheduling.LoadBatchEnabled = true
	svc := &OpenAIGatewayService{
		accountRepo:        repo,
		concurrencyService: NewConcurrencyService(cache),
		cfg:                cfg,
	}

	poolCtx := WithCompositeRouteDecision(context.Background(), CompositeRouteDecision{
		Matched:               true,
		Source:                CompositeRouteSourceAccountPool,
		PublicModel:           "k3.1-pro",
		CandidatePlatforms:    []string{PlatformKimi, PlatformOpenCodeGo},
		RequiredClaimStrength: CompositeClaimExplicit,
	})

	selection, err := svc.SelectAccountWithLoadAwareness(poolCtx, &groupID, "", "k3.1-pro", nil)
	require.NoError(t, err)
	require.Equal(t, int64(60), selection.Account.ID)
	selection.ReleaseFunc()

	scheduler := newDefaultOpenAIAccountScheduler(svc, nil)
	selection, _, err = scheduler.Select(poolCtx, OpenAIAccountScheduleRequest{
		GroupID:        &groupID,
		Platform:       PlatformOpenAI,
		RequestedModel: "k3.1-pro",
	})
	require.NoError(t, err)
	require.Equal(t, int64(60), selection.Account.ID)
	selection.ReleaseFunc()

	cache.loads[60] = 4
	selection, _, err = scheduler.Select(poolCtx, OpenAIAccountScheduleRequest{
		GroupID:        &groupID,
		Platform:       PlatformOpenAI,
		RequestedModel: "k3.1-pro",
	})
	require.NoError(t, err)
	require.Equal(t, int64(39), selection.Account.ID)
	selection.ReleaseFunc()

	repo.accounts[0].Priority = 1
	repo.accounts[1].Priority = 2
	cache.loads = map[int64]int{60: 0, 39: 0}
	selection, _, err = scheduler.Select(poolCtx, OpenAIAccountScheduleRequest{
		GroupID:        &groupID,
		Platform:       PlatformOpenAI,
		RequestedModel: "k3.1-pro",
	})
	require.NoError(t, err)
	require.Equal(t, int64(39), selection.Account.ID)
	selection.ReleaseFunc()
}
