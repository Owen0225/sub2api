package service

import (
	"context"
	mathrand "math/rand"
	"sort"
	"strings"
	"time"
)

func compositePoolPlatformRank(ctx context.Context, requestedModel, platform string) int {
	if !GenericCompositePoolActive(ctx) {
		return 0
	}
	model, ok := RequestedPublicModelFromContext(ctx)
	if !ok || model == "" {
		model = strings.TrimSpace(requestedModel)
	}
	nativePlatform, detected := DetectModelPlatform(model)
	if !detected {
		return 0
	}
	if platform == nativePlatform {
		return 0
	}
	if platform == PlatformOpenCodeGo {
		return 1
	}
	return 2
}

func filterByMinCompositePoolPlatformRank(ctx context.Context, requestedModel string, accounts []accountWithLoad) []accountWithLoad {
	if len(accounts) <= 1 || !GenericCompositePoolActive(ctx) {
		return accounts
	}
	minRank := compositePoolPlatformRank(ctx, requestedModel, accounts[0].account.Platform)
	allEqual := true
	for idx := 1; idx < len(accounts); idx++ {
		rank := compositePoolPlatformRank(ctx, requestedModel, accounts[idx].account.Platform)
		if rank != minRank {
			allEqual = false
			if rank < minRank {
				minRank = rank
			}
		}
	}
	if allEqual {
		return accounts
	}
	result := make([]accountWithLoad, 0, len(accounts))
	for _, item := range accounts {
		if compositePoolPlatformRank(ctx, requestedModel, item.account.Platform) == minRank {
			result = append(result, item)
		}
	}
	return result
}

func shuffleWithinSortGroupsWithCompositeRank(ctx context.Context, requestedModel string, accounts []accountWithLoad) {
	if !GenericCompositePoolActive(ctx) {
		shuffleWithinSortGroups(accounts)
		return
	}
	if len(accounts) <= 1 {
		return
	}
	start := 0
	for start < len(accounts) {
		end := start + 1
		startRank := compositePoolPlatformRank(ctx, requestedModel, accounts[start].account.Platform)
		for end < len(accounts) &&
			sameAccountWithLoadGroup(accounts[start], accounts[end]) &&
			compositePoolPlatformRank(ctx, requestedModel, accounts[end].account.Platform) == startRank {
			end++
		}
		if end-start > 1 {
			mathrand.Shuffle(end-start, func(left, right int) {
				accounts[start+left], accounts[start+right] = accounts[start+right], accounts[start+left]
			})
		}
		start = end
	}
}

func sortAccountsByPriorityPlatformRankAndLastUsed(ctx context.Context, requestedModel string, accounts []*Account, preferOAuth bool) {
	if !GenericCompositePoolActive(ctx) {
		sortAccountsByPriorityAndLastUsed(accounts, preferOAuth)
		return
	}
	sort.SliceStable(accounts, func(leftIdx, rightIdx int) bool {
		left, right := accounts[leftIdx], accounts[rightIdx]
		if left.Priority != right.Priority {
			return left.Priority < right.Priority
		}
		leftRank := compositePoolPlatformRank(ctx, requestedModel, left.Platform)
		rightRank := compositePoolPlatformRank(ctx, requestedModel, right.Platform)
		if leftRank != rightRank {
			return leftRank < rightRank
		}
		switch {
		case left.LastUsedAt == nil && right.LastUsedAt != nil:
			return true
		case left.LastUsedAt != nil && right.LastUsedAt == nil:
			return false
		case left.LastUsedAt == nil && right.LastUsedAt == nil:
			if preferOAuth && left.Type != right.Type {
				return left.Type == AccountTypeOAuth
			}
			return false
		default:
			return left.LastUsedAt.Before(*right.LastUsedAt)
		}
	})
	shuffleWithinPriorityPlatformRankAndLastUsed(ctx, requestedModel, accounts, preferOAuth)
}

func shuffleWithinPriorityPlatformRankAndLastUsed(ctx context.Context, requestedModel string, accounts []*Account, preferOAuth bool) {
	if len(accounts) <= 1 {
		return
	}
	start := 0
	for start < len(accounts) {
		end := start + 1
		startRank := compositePoolPlatformRank(ctx, requestedModel, accounts[start].Platform)
		for end < len(accounts) &&
			sameAccountGroup(accounts[start], accounts[end]) &&
			compositePoolPlatformRank(ctx, requestedModel, accounts[end].Platform) == startRank {
			end++
		}
		if end-start > 1 {
			if preferOAuth {
				oauth := make([]*Account, 0, end-start)
				others := make([]*Account, 0, end-start)
				for _, acc := range accounts[start:end] {
					if acc.Type == AccountTypeOAuth {
						oauth = append(oauth, acc)
					} else {
						others = append(others, acc)
					}
				}
				if len(oauth) > 1 {
					mathrand.Shuffle(len(oauth), func(left, right int) { oauth[left], oauth[right] = oauth[right], oauth[left] })
				}
				if len(others) > 1 {
					mathrand.Shuffle(len(others), func(left, right int) { others[left], others[right] = others[right], others[left] })
				}
				copy(accounts[start:], oauth)
				copy(accounts[start+len(oauth):], others)
			} else {
				mathrand.Shuffle(end-start, func(left, right int) {
					accounts[start+left], accounts[start+right] = accounts[start+right], accounts[start+left]
				})
			}
		}
		start = end
	}
}

func sortAccountsByPriorityPlatformRankOnly(ctx context.Context, requestedModel string, accounts []*Account, preferOAuth bool) {
	if !GenericCompositePoolActive(ctx) {
		sortAccountsByPriorityOnly(accounts, preferOAuth)
		return
	}
	sort.SliceStable(accounts, func(leftIdx, rightIdx int) bool {
		left, right := accounts[leftIdx], accounts[rightIdx]
		if left.Priority != right.Priority {
			return left.Priority < right.Priority
		}
		leftRank := compositePoolPlatformRank(ctx, requestedModel, left.Platform)
		rightRank := compositePoolPlatformRank(ctx, requestedModel, right.Platform)
		if leftRank != rightRank {
			return leftRank < rightRank
		}
		if preferOAuth && left.Type != right.Type {
			return left.Type == AccountTypeOAuth
		}
		return false
	})
}

func shuffleWithinPriorityAndCompositePlatformRank(ctx context.Context, requestedModel string, accounts []*Account) {
	if !GenericCompositePoolActive(ctx) {
		shuffleWithinPriority(accounts)
		return
	}
	if len(accounts) <= 1 {
		return
	}
	rng := mathrand.New(mathrand.NewSource(time.Now().UnixNano()))
	start := 0
	for start < len(accounts) {
		priority := accounts[start].Priority
		rank := compositePoolPlatformRank(ctx, requestedModel, accounts[start].Platform)
		end := start + 1
		for end < len(accounts) &&
			accounts[end].Priority == priority &&
			compositePoolPlatformRank(ctx, requestedModel, accounts[end].Platform) == rank {
			end++
		}
		if end-start > 1 {
			rng.Shuffle(end-start, func(left, right int) {
				accounts[start+left], accounts[start+right] = accounts[start+right], accounts[start+left]
			})
		}
		start = end
	}
}

func partitionOpenAIAccountsByCompositePoolRank(ctx context.Context, requestedModel string, accounts []*Account) [][]*Account {
	if len(accounts) <= 1 || !openAICompositePoolActive(ctx) {
		return [][]*Account{accounts}
	}
	firstRank := compositePoolPlatformRank(ctx, requestedModel, accounts[0].Platform)
	hasDistinctRanks := false
	for idx := 1; idx < len(accounts); idx++ {
		if compositePoolPlatformRank(ctx, requestedModel, accounts[idx].Platform) != firstRank {
			hasDistinctRanks = true
			break
		}
	}
	if !hasDistinctRanks {
		return [][]*Account{accounts}
	}

	ordered := append([]*Account(nil), accounts...)
	sort.SliceStable(ordered, func(leftIdx, rightIdx int) bool {
		left, right := ordered[leftIdx], ordered[rightIdx]
		if left.Priority != right.Priority {
			return left.Priority < right.Priority
		}
		leftRank := compositePoolPlatformRank(ctx, requestedModel, left.Platform)
		rightRank := compositePoolPlatformRank(ctx, requestedModel, right.Platform)
		return leftRank < rightRank
	})

	var tiers [][]*Account
	start := 0
	for start < len(ordered) {
		priority := ordered[start].Priority
		rank := compositePoolPlatformRank(ctx, requestedModel, ordered[start].Platform)
		end := start + 1
		for end < len(ordered) &&
			ordered[end].Priority == priority &&
			compositePoolPlatformRank(ctx, requestedModel, ordered[end].Platform) == rank {
			end++
		}
		tiers = append(tiers, ordered[start:end])
		start = end
	}
	return tiers
}
