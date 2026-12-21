ALTER TABLE groups
    ADD COLUMN long_context_threshold_tokens INTEGER NOT NULL DEFAULT 0
        CHECK (long_context_threshold_tokens BETWEEN 0 AND 1000000000),
    ADD COLUMN long_context_rate_multiplier DOUBLE PRECISION NOT NULL DEFAULT 1
        CHECK (long_context_rate_multiplier BETWEEN 1 AND 1000);

COMMENT ON COLUMN groups.long_context_threshold_tokens IS '自定义长上下文阈值（不含该值）；0 沿用模型/渠道规则';
COMMENT ON COLUMN groups.long_context_rate_multiplier IS '超过自定义阈值后，普通整单 Token 费用的倍率';
