//go:build unit

package service

import (
	"context"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGroupLongContextOverrideBillingAndDisplay(t *testing.T) {
	ctx := context.Background()
	model := "gemini-2.5-pro"
	cutoff := 200000
	bs, resolver := newTokenCostTestEnv(t, PlatformGemini, []ChannelModelPricing{{
		Platform: PlatformGemini, Models: []string{model}, BillingMode: BillingModeToken,
		Intervals: []PricingInterval{
			{MinTokens: 0, MaxTokens: &cutoff, InputPrice: new(10e-6), OutputPrice: new(40e-6), CacheWritePrice: new(8e-6), CacheReadPrice: new(2e-6)},
			{MinTokens: cutoff, InputPrice: new(50e-6), OutputPrice: new(80e-6), CacheWritePrice: new(48e-6), CacheReadPrice: new(12e-6)},
		},
	}}, geminiLadderCatalogStub(t))

	for _, tc := range []struct {
		name       string
		threshold  int
		multiplier float64
	}{
		{"256k at 2x", 256000, 2},
		{"358k at 2.5x", 358000, 2.5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			group := &Group{ID: 100, Platform: PlatformGemini, LongContextPricingEnabled: true,
				LongContextThresholdTokens: tc.threshold, LongContextRateMultiplier: tc.multiplier}
			for _, delta := range []int{-1, 0, 1} {
				tokens := UsageTokens{InputTokens: 180000, CacheCreationTokens: 60000, CacheReadTokens: tc.threshold - 240000 + delta, OutputTokens: 100000}
				got, err := bs.CalculateTokenCostForRequest(TokenCostRequest{Ctx: ctx, Model: model, Group: group, Tokens: tokens, RateMultiplier: 1.2, Resolver: resolver})
				require.NoError(t, err)
				rate := 1.0
				if delta > 0 {
					rate = tc.multiplier
				}
				require.InDelta(t, float64(tokens.InputTokens)*10e-6*rate, got.InputCost, 1e-9)
				require.InDelta(t, float64(tokens.OutputTokens)*40e-6*rate, got.OutputCost, 1e-9)
				require.InDelta(t, float64(tokens.CacheCreationTokens)*8e-6*rate, got.CacheCreationCost, 1e-9)
				require.InDelta(t, float64(tokens.CacheReadTokens)*2e-6*rate, got.CacheReadCost, 1e-9)
				require.InDelta(t, got.TotalCost*1.2, got.ActualCost, 1e-9)
				require.Equal(t, delta > 0, got.LongContextBillingApplied)
			}
			schedule, err := bs.ResolveContextPricingSchedule(ctx, resolver, ContextPricingScheduleInput{Model: model, Group: group})
			require.NoError(t, err)
			require.Len(t, schedule.Tiers, 2)
			require.Equal(t, tc.threshold, *schedule.Tiers[0].MaxTokens)
			require.Equal(t, tc.threshold, schedule.Tiers[1].MinTokens)
			require.InDelta(t, 40e-6*tc.multiplier, *schedule.Tiers[1].Output, 1e-9)
		})
	}

	tokens := UsageTokens{InputTokens: 270000, OutputTokens: 8}
	legacy := &Group{ID: 100, Platform: PlatformGemini, LongContextPricingEnabled: true}
	cost, err := bs.CalculateTokenCostForRequest(TokenCostRequest{Ctx: ctx, Model: model, Group: legacy, Tokens: tokens, RateMultiplier: 1, Resolver: resolver})
	require.NoError(t, err)
	require.InDelta(t, 270000*50e-6, cost.InputCost, 1e-9)
	legacy.LongContextPricingEnabled = false
	legacy.LongContextThresholdTokens = 256000
	legacy.LongContextRateMultiplier = 3
	cost, err = bs.CalculateTokenCostForRequest(TokenCostRequest{Ctx: ctx, Model: model, Group: legacy, Tokens: tokens, RateMultiplier: 1, Resolver: resolver})
	require.NoError(t, err)
	require.InDelta(t, 270000*10e-6, cost.InputCost, 1e-9)
	require.False(t, cost.LongContextBillingApplied)
}

func TestGroupLongContextOverrideKeepsNonTokenPricing(t *testing.T) {
	bs, resolver := newTokenCostTestEnv(t, PlatformGemini, nil, geminiLadderCatalogStub(t))
	group := &Group{ID: 100, LongContextPricingEnabled: true, LongContextThresholdTokens: 256000, LongContextRateMultiplier: 2,
		ModelPricing: []ChannelModelPricing{{Models: []string{"flat"}, BillingMode: BillingModePerRequest, PerRequestPrice: new(0.5)}}}
	got, err := bs.CalculateTokenCostForRequest(TokenCostRequest{Ctx: context.Background(), Model: "flat", Group: group,
		Tokens: UsageTokens{InputTokens: 400000}, RateMultiplier: 1, Resolver: resolver})
	require.NoError(t, err)
	require.Equal(t, 0.5, got.ActualCost)
	require.False(t, got.LongContextBillingApplied)
}

func TestGroupLongContextOverrideValidationAndPartialUpdate(t *testing.T) {
	g := &Group{}
	require.NoError(t, applyGroupLongContextOverride(g, nil, nil))
	require.Equal(t, 1.0, g.LongContextRateMultiplier)
	require.NoError(t, applyGroupLongContextOverride(g, new(358000), new(2.5)))
	require.NoError(t, applyGroupLongContextOverride(g, nil, new(1.75)))
	require.Equal(t, 358000, g.LongContextThresholdTokens)
	require.Equal(t, 1.75, g.LongContextRateMultiplier)
	require.Error(t, applyGroupLongContextOverride(g, new(-1), nil))
	require.Error(t, applyGroupLongContextOverride(g, new(1_000_000_001), nil))
	require.Error(t, applyGroupLongContextOverride(g, nil, new(0.99)))
	require.Error(t, applyGroupLongContextOverride(g, nil, new(math.Inf(1))))
	require.NoError(t, applyGroupLongContextOverride(g, new(0), nil))
	_, _, enabled := g.longContextOverride()
	require.False(t, enabled)
}
