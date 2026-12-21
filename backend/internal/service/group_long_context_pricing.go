package service

// A configured group tier replaces channel and model context tiers for the
// customer price. Account/provider cost keeps its independent pricing rules.
func (g *Group) longContextOverride() (threshold int, multiplier float64, enabled bool) {
	if g == nil || !g.LongContextPricingEnabled || g.LongContextThresholdTokens <= 0 ||
		!(g.LongContextRateMultiplier >= 1 && g.LongContextRateMultiplier <= 1000) {
		return 0, 1, false
	}
	return g.LongContextThresholdTokens, g.LongContextRateMultiplier, true
}

func tokenContextSize(tokens UsageTokens) int {
	return tokens.InputTokens + tokens.CacheCreationTokens + tokens.CacheReadTokens
}

func applyGroupLongContextRate(cost *CostBreakdown, contextSize, threshold int, multiplier float64) {
	if contextSize <= threshold {
		return
	}
	ordinaryCost := cost.ActualCost
	applyCostBreakdownMultiplier(cost, multiplier)
	cost.LongContextBillingApplied = cost.ActualCost > ordinaryCost
}
