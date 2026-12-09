package routes

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	servermiddleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type compositeFailoverTestAccountRepo struct {
	service.AccountRepository
	accounts []service.Account
}

func (r *compositeFailoverTestAccountRepo) cloneAccounts(items []service.Account) []service.Account {
	out := make([]service.Account, 0, len(items))
	for _, acc := range items {
		copied := acc
		creds := make(map[string]any, len(acc.Credentials))
		for key, val := range acc.Credentials {
			creds[key] = val
		}
		copied.Credentials = creds
		out = append(out, copied)
	}
	return out
}

func (r *compositeFailoverTestAccountRepo) GetByID(_ context.Context, id int64) (*service.Account, error) {
	for _, acc := range r.accounts {
		if acc.ID == id {
			copied := acc
			return &copied, nil
		}
	}
	return nil, nil
}

func (r *compositeFailoverTestAccountRepo) GetByIDs(_ context.Context, ids []int64) ([]*service.Account, error) {
	out := make([]*service.Account, 0, len(ids))
	for _, id := range ids {
		if acc, err := r.GetByID(context.Background(), id); err == nil && acc != nil {
			out = append(out, acc)
		}
	}
	return out, nil
}

func (r *compositeFailoverTestAccountRepo) ListSchedulable(context.Context) ([]service.Account, error) {
	out := make([]service.Account, 0, len(r.accounts))
	for _, acc := range r.accounts {
		if acc.IsSchedulable() {
			out = append(out, acc)
		}
	}
	return r.cloneAccounts(out), nil
}

func (r *compositeFailoverTestAccountRepo) ListSchedulableByPlatform(_ context.Context, platform string) ([]service.Account, error) {
	return r.ListSchedulableByPlatforms(context.Background(), []string{platform})
}

func (r *compositeFailoverTestAccountRepo) ListSchedulableByPlatforms(_ context.Context, platforms []string) ([]service.Account, error) {
	out := make([]service.Account, 0, len(r.accounts))
	for _, acc := range r.accounts {
		if !acc.IsSchedulable() {
			continue
		}
		for _, platform := range platforms {
			if acc.Platform == platform {
				out = append(out, acc)
				break
			}
		}
	}
	return r.cloneAccounts(out), nil
}

func (r *compositeFailoverTestAccountRepo) ListSchedulableUngroupedByPlatform(_ context.Context, platform string) ([]service.Account, error) {
	return r.ListSchedulableByPlatform(context.Background(), platform)
}

func (r *compositeFailoverTestAccountRepo) ListSchedulableUngroupedByPlatforms(_ context.Context, platforms []string) ([]service.Account, error) {
	return r.ListSchedulableByPlatforms(context.Background(), platforms)
}

func (r *compositeFailoverTestAccountRepo) ListSchedulableByGroupIDAndPlatform(_ context.Context, groupID int64, platform string) ([]service.Account, error) {
	return r.ListSchedulableByGroupIDAndPlatforms(context.Background(), groupID, []string{platform})
}

func (r *compositeFailoverTestAccountRepo) ListSchedulableByGroupIDAndPlatforms(_ context.Context, groupID int64, platforms []string) ([]service.Account, error) {
	out := make([]service.Account, 0, len(r.accounts))
	for _, acc := range r.accounts {
		if !acc.IsSchedulable() {
			continue
		}
		matchedPlatform := false
		for _, platform := range platforms {
			if acc.Platform == platform {
				matchedPlatform = true
				break
			}
		}
		if !matchedPlatform {
			continue
		}
		for _, id := range acc.GroupIDs {
			if id == groupID {
				out = append(out, acc)
				break
			}
		}
	}
	return r.cloneAccounts(out), nil
}

func (r *compositeFailoverTestAccountRepo) ListModelAvailabilityCandidates(_ context.Context, groupID *int64, platforms []string, _ bool) ([]service.Account, error) {
	if groupID == nil {
		return nil, nil
	}
	return r.ListSchedulableByGroupIDAndPlatforms(context.Background(), *groupID, platforms)
}

type compositeFailoverTestGroupRepo struct {
	service.GroupRepository
	group *service.Group
}

func (r *compositeFailoverTestGroupRepo) GetByID(context.Context, int64) (*service.Group, error) {
	return r.group, nil
}

func (r *compositeFailoverTestGroupRepo) GetByIDLite(context.Context, int64) (*service.Group, error) {
	return r.group, nil
}

type compositeFailoverTestConcurrencyCache struct {
	service.ConcurrencyCache
}

func (c *compositeFailoverTestConcurrencyCache) AcquireUserSlot(context.Context, int64, int, string) (bool, error) {
	return true, nil
}
func (c *compositeFailoverTestConcurrencyCache) ReleaseUserSlot(context.Context, int64, string) error {
	return nil
}
func (c *compositeFailoverTestConcurrencyCache) AcquireAccountSlot(context.Context, int64, int, string) (bool, error) {
	return true, nil
}
func (c *compositeFailoverTestConcurrencyCache) ReleaseAccountSlot(context.Context, int64, string) error {
	return nil
}
func (c *compositeFailoverTestConcurrencyCache) GetAccountConcurrency(context.Context, int64) (int, error) {
	return 0, nil
}
func (c *compositeFailoverTestConcurrencyCache) GetAccountConcurrencyBatch(_ context.Context, ids []int64) (map[int64]int, error) {
	out := make(map[int64]int, len(ids))
	for _, id := range ids {
		out[id] = 0
	}
	return out, nil
}
func (c *compositeFailoverTestConcurrencyCache) GetAccountWaitingCount(context.Context, int64) (int, error) {
	return 0, nil
}
func (c *compositeFailoverTestConcurrencyCache) IncrementAccountWaitCount(context.Context, int64, int) (bool, error) {
	return true, nil
}
func (c *compositeFailoverTestConcurrencyCache) DecrementAccountWaitCount(context.Context, int64) error {
	return nil
}
func (c *compositeFailoverTestConcurrencyCache) IncrementWaitCount(context.Context, int64, int) (bool, error) {
	return true, nil
}
func (c *compositeFailoverTestConcurrencyCache) DecrementWaitCount(context.Context, int64) error {
	return nil
}
func (c *compositeFailoverTestConcurrencyCache) GetUserConcurrency(context.Context, int64) (int, error) {
	return 0, nil
}

type compositeFailoverTestRouteRepo struct {
	service.CompositeModelRouteRepository
	routes []service.CompositeModelRoute
}

func (r *compositeFailoverTestRouteRepo) ListByGroup(context.Context, int64, bool) ([]service.CompositeModelRoute, error) {
	return append([]service.CompositeModelRoute(nil), r.routes...), nil
}

type compositeFailoverTestUpstream struct {
	service.HTTPUpstream
	mu        sync.Mutex
	calledIDs []int64
	statuses  map[int64]int
}

func (u *compositeFailoverTestUpstream) Do(req *http.Request, _ string, accountID int64, _ int) (*http.Response, error) {
	return u.handle(req, accountID), nil
}

func (u *compositeFailoverTestUpstream) DoWithTLS(req *http.Request, _ string, accountID int64, _ int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	return u.handle(req, accountID), nil
}

func (u *compositeFailoverTestUpstream) handle(req *http.Request, accountID int64) *http.Response {
	u.mu.Lock()
	u.calledIDs = append(u.calledIDs, accountID)
	status := http.StatusOK
	if u.statuses != nil {
		if configured, ok := u.statuses[accountID]; ok {
			status = configured
		}
	}
	u.mu.Unlock()

	if status != http.StatusOK {
		return &http.Response{
			StatusCode: status,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"error":{"type":"upstream_error","message":"provider failure"}}`)),
		}
	}
	if strings.HasSuffix(req.URL.Path, "/chat/completions") {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body: io.NopCloser(strings.NewReader(
				`{"id":"chatcmpl-1","object":"chat.completion","model":"glm-5.3","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`,
			)),
		}
	}
	sse := "event: message_start\n" +
		`data: {"type":"message_start","message":{"id":"msg-1","type":"message","role":"assistant","model":"glm-5.3","content":[],"stop_reason":null,"usage":{"input_tokens":1,"output_tokens":1}}}` + "\n\n" +
		"event: content_block_start\n" +
		`data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}` + "\n\n" +
		"event: content_block_delta\n" +
		`data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"ok"}}` + "\n\n" +
		"event: content_block_stop\n" +
		`data: {"type":"content_block_stop","index":0}` + "\n\n" +
		"event: message_delta\n" +
		`data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":1}}` + "\n\n" +
		"event: message_stop\n" +
		`data: {"type":"message_stop"}` + "\n\n"
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
		Body:       io.NopCloser(strings.NewReader(sse)),
	}
}

func (u *compositeFailoverTestUpstream) snapshotIDs() []int64 {
	u.mu.Lock()
	defer u.mu.Unlock()
	return append([]int64(nil), u.calledIDs...)
}

func buildCompositeFailoverTestRouter(
	accounts []service.Account,
	explicitRoutes []service.CompositeModelRoute,
	statuses map[int64]int,
) (*gin.Engine, *compositeFailoverTestUpstream) {
	gin.SetMode(gin.TestMode)
	groupID := int64(7)
	group := &service.Group{ID: groupID, Platform: service.PlatformComposite, Status: service.StatusActive}
	user := &service.User{ID: 101, Status: service.StatusActive}
	apiKey := &service.APIKey{ID: 102, GroupID: &groupID, User: user, Group: group}

	repo := &compositeFailoverTestAccountRepo{accounts: accounts}
	groupRepo := &compositeFailoverTestGroupRepo{group: group}
	upstream := &compositeFailoverTestUpstream{statuses: statuses}
	var routeRepo service.CompositeModelRouteRepository
	if len(explicitRoutes) > 0 {
		routeRepo = &compositeFailoverTestRouteRepo{routes: explicitRoutes}
	}
	compositeResolver := service.NewCompositeRouteResolver(routeRepo)

	cfg := &config.Config{RunMode: config.RunModeSimple}
	cfg.Gateway.MaxBodySize = 1024 * 1024
	cfg.Gateway.TextMaxBodySize = 1024 * 1024
	cfg.Gateway.MaxAccountSwitches = 5
	cfg.Security.URLAllowlist.AllowInsecureHTTP = true

	billingService := service.NewBillingService(cfg, nil)
	billingCache := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
	concurrencyService := service.NewConcurrencyService(&compositeFailoverTestConcurrencyCache{})
	deferred := &service.DeferredService{}

	genericGateway := service.NewGatewayService(
		repo, groupRepo, nil, nil, nil, nil, nil, nil, cfg, nil,
		concurrencyService, billingService, nil, billingCache, nil,
		upstream, deferred, nil, nil, nil, nil, nil, nil, nil, nil,
		compositeResolver, nil, nil,
	)
	openAIGateway := service.NewOpenAIGatewayService(
		repo, nil, nil, nil, nil, nil, nil, cfg, nil, nil,
		billingService, nil, billingCache, upstream, deferred,
		nil, nil, nil, nil, nil, nil, nil,
	)
	handlers := &handler.Handlers{
		Gateway: handler.NewGatewayHandler(
			genericGateway, openAIGateway, nil, nil, nil,
			concurrencyService, billingCache, nil, nil, nil, nil, nil, nil,
			cfg, nil,
		),
		OpenAIGateway: handler.NewOpenAIGatewayHandler(
			openAIGateway, concurrencyService, billingCache, &service.APIKeyService{},
			nil, nil, nil, nil, cfg,
		),
		AsyncImage: handler.NewAsyncImageHandler(nil, nil),
	}
	router := gin.New()
	RegisterGatewayRoutes(
		router,
		handlers,
		servermiddleware.APIKeyAuthMiddleware(func(c *gin.Context) {
			c.Set(string(servermiddleware.ContextKeyAPIKey), apiKey)
			c.Set(string(servermiddleware.ContextKeyUser), servermiddleware.AuthSubject{UserID: user.ID, Concurrency: 4})
			c.Next()
		}),
		nil, nil, nil, nil,
		compositeResolver,
		cfg,
	)
	return router, upstream
}

func TestCompositeFailoverAcrossProvidersPrefersNativeThenOpenCodeGoThenAnthropic(t *testing.T) {
	groupID := int64(7)
	accounts := []service.Account{
		{
			ID: 11, Name: "ollama-anthropic", Platform: service.PlatformAnthropic, Type: service.AccountTypeAPIKey,
			Status: service.StatusActive, Schedulable: true, Concurrency: 4, Priority: 1,
			Credentials: map[string]any{
				"api_key":       "k-anth",
				"base_url":      "https://ollama.example.test",
				"model_mapping": map[string]any{"glm-5.3": "glm-5.3"},
			},
			GroupIDs: []int64{groupID},
		},
		{
			ID: 39, Name: "opencode-go", Platform: service.PlatformOpenCodeGo, Type: service.AccountTypeAPIKey,
			Status: service.StatusActive, Schedulable: true, Concurrency: 4, Priority: 1,
			Credentials: map[string]any{
				"api_key":       "k-ocg",
				"base_url":      "https://opencode.example.test/v1",
				"model_mapping": map[string]any{"glm-5.3": "glm-5.3"},
			},
			GroupIDs: []int64{groupID},
		},
		{
			ID: 34, Name: "zhipu-native", Platform: service.PlatformZhipu, Type: service.AccountTypeAPIKey,
			Status: service.StatusActive, Schedulable: true, Concurrency: 4, Priority: 1,
			Credentials: map[string]any{
				"api_key":       "k-zhipu",
				"base_url":      "https://zhipu.example.test/v1",
				"model_mapping": map[string]any{"glm-5.3": "glm-5.3"},
			},
			GroupIDs: []int64{groupID},
		},
	}

	cases := []struct {
		name       string
		statuses   map[int64]int
		explicit   []service.CompositeModelRoute
		wantStatus int
		wantIDs    []int64
	}{
		{
			name:       "healthy primary picks zhipu",
			statuses:   nil,
			wantStatus: http.StatusOK,
			wantIDs:    []int64{34},
		},
		{
			name:       "zhipu 503 fails over to opencode_go",
			statuses:   map[int64]int{34: http.StatusServiceUnavailable},
			wantStatus: http.StatusOK,
			wantIDs:    []int64{34, 39},
		},
		{
			name:       "zhipu 429 and opencode_go 503 fail over to anthropic",
			statuses:   map[int64]int{34: http.StatusTooManyRequests, 39: http.StatusServiceUnavailable},
			wantStatus: http.StatusOK,
			wantIDs:    []int64{34, 39, 11},
		},
		{
			name:       "bad request stops without failover",
			statuses:   map[int64]int{34: http.StatusBadRequest},
			wantStatus: http.StatusBadRequest,
			wantIDs:    []int64{34},
		},
		{
			name: "explicit route stays pinned to opencode_go",
			explicit: []service.CompositeModelRoute{{
				ID:             1,
				GroupID:        groupID,
				Enabled:        true,
				PublicModel:    "glm-5.3",
				MatchType:      service.CompositeRouteMatchExact,
				Endpoint:       service.CompositeRouteEndpointAny,
				TargetPlatform: service.PlatformOpenCodeGo,
			}},
			statuses:   map[int64]int{39: http.StatusServiceUnavailable},
			wantStatus: http.StatusBadGateway,
			wantIDs:    []int64{39},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			router, upstream := buildCompositeFailoverTestRouter(accounts, tc.explicit, tc.statuses)
			recorder := httptest.NewRecorder()
			req := httptest.NewRequest(
				http.MethodPost,
				"/v1/chat/completions",
				strings.NewReader(`{"model":"glm-5.3","messages":[{"role":"user","content":"hello"}]}`),
			)
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(recorder, req)
			require.Equal(t, tc.wantStatus, recorder.Code, recorder.Body.String())
			require.Equal(t, tc.wantIDs, upstream.snapshotIDs())
		})
	}
}

func TestCompositeFailoverK31ProPrefersKimiThenFallsBackToOpenCodeGo(t *testing.T) {
	groupID := int64(7)
	accounts := []service.Account{
		{
			ID: 39, Name: "opencode-go", Platform: service.PlatformOpenCodeGo, Type: service.AccountTypeAPIKey,
			Status: service.StatusActive, Schedulable: true, Concurrency: 4, Priority: 1,
			Credentials: map[string]any{
				"api_key":       "k-ocg",
				"base_url":      "https://opencode.example.test/v1",
				"model_mapping": map[string]any{"k3.1-pro": "kimi-k3.1-pro"},
			},
			GroupIDs: []int64{groupID},
		},
		{
			ID: 60, Name: "kimi-native", Platform: service.PlatformKimi, Type: service.AccountTypeAPIKey,
			Status: service.StatusActive, Schedulable: true, Concurrency: 4, Priority: 1,
			Credentials: map[string]any{
				"api_key":       "k-kimi",
				"base_url":      "https://kimi.example.test/v1",
				"model_mapping": map[string]any{"k3.1-pro": "kimi-k3.1-pro"},
			},
			GroupIDs: []int64{groupID},
		},
	}

	router, upstream := buildCompositeFailoverTestRouter(accounts, nil, map[int64]int{60: http.StatusServiceUnavailable})
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(
		http.MethodPost,
		"/v1/chat/completions",
		strings.NewReader(`{"model":"k3.1-pro","messages":[{"role":"user","content":"hello"}]}`),
	)
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recorder, req)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.Equal(t, []int64{60, 39}, upstream.snapshotIDs())
}
