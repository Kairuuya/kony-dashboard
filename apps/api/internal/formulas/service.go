package formulas

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type FormulaMode string

const (
	ModeStructured FormulaMode = "structured"
	ModeDSL        FormulaMode = "dsl"
)

type FormulaRule struct {
	RuleKey              string          `json:"ruleKey"`
	Label                string          `json:"label"`
	Description          string          `json:"description"`
	Category             string          `json:"category"`
	ActiveMode           FormulaMode     `json:"activeMode"`
	StructuredConfig     json.RawMessage `json:"structuredConfig"`
	DSLExpression        string          `json:"dslExpression"`
	DefaultDSLExpression string          `json:"defaultDslExpression"`
	UpdatedAt            time.Time       `json:"updatedAt"`
}

type ValidationResult struct {
	Valid         bool              `json:"valid"`
	Error         string            `json:"error,omitempty"`
	PreviewResult *float64          `json:"previewResult,omitempty"`
	Variables     map[string]string `json:"variables"`
}

type UpdateRuleRequest struct {
	ActiveMode       FormulaMode     `json:"activeMode"`
	StructuredConfig json.RawMessage `json:"structuredConfig"`
	DSLExpression    string          `json:"dslExpression"`
}

type Repository interface {
	ListRules(ctx context.Context) ([]FormulaRule, error)
	GetRule(ctx context.Context, key string) (FormulaRule, error)
	UpdateRule(ctx context.Context, key string, req UpdateRuleRequest, userID *uuid.UUID) (FormulaRule, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context) ([]FormulaRule, error) {
	return s.repo.ListRules(ctx)
}

func (s *Service) ValidateDSL(expr string) ValidationResult {
	node, err := ParseAndValidate(expr)
	if err != nil {
		return ValidationResult{
			Valid:     false,
			Error:     err.Error(),
			Variables: AllowedVariables,
		}
	}

	sampleVars := map[string]Value{
		"machine_type":            StrVal("PACKING"),
		"quantity":                NumVal(120),
		"packing_ct":              NumVal(101),
		"packing_mp":              NumVal(2),
		"prepare_ct":              NumVal(60),
		"prepare_mp":              NumVal(1),
		"production_ct":           NumVal(18000),
		"production_mp":           NumVal(2),
		"production_cycle":        NumVal(1),
		"pva_pouring_hours":       NumVal(2.5),
		"drum_pouring_hours":      NumVal(1.5),
		"spray_ct":                NumVal(900),
		"spray_mp":                NumVal(2),
		"total_loading_hours":     NumVal(118.24),
		"available_working_hours": NumVal(120),
		"planning_tonnage":        NumVal(15805),
		"actual_material_input":   NumVal(15600),
		"actual_output":           NumVal(15500),
	}
	res, err := node.Eval(sampleVars)
	if err != nil {
		return ValidationResult{
			Valid:     false,
			Error:     err.Error(),
			Variables: AllowedVariables,
		}
	}
	val, _ := res.AsFloat()
	return ValidationResult{
		Valid:         true,
		PreviewResult: &val,
		Variables:     AllowedVariables,
	}
}

func (s *Service) Update(ctx context.Context, key string, req UpdateRuleRequest, userID *uuid.UUID) (FormulaRule, error) {
	if req.ActiveMode != ModeStructured && req.ActiveMode != ModeDSL {
		return FormulaRule{}, fmt.Errorf("invalid activeMode %q", req.ActiveMode)
	}
	if req.ActiveMode == ModeDSL {
		v := s.ValidateDSL(req.DSLExpression)
		if !v.Valid {
			return FormulaRule{}, fmt.Errorf("invalid DSL expression: %s", v.Error)
		}
	}
	if len(req.StructuredConfig) == 0 {
		req.StructuredConfig = json.RawMessage(`{}`)
	}
	return s.repo.UpdateRule(ctx, key, req, userID)
}

// DefaultRules returns the 8 built-in formula rules matching the migration seed.
func DefaultRules() []FormulaRule {
	now := time.Now().UTC()
	return []FormulaRule{
		{
			RuleKey:              "packing_loading_hours",
			Label:                "Packing Loading Hours (MH)",
			Description:          "Menghitung jam kerja packing berdasarkan Quantity, Packing CT, dan Packing MP.",
			Category:             "loading",
			ActiveMode:           ModeStructured,
			StructuredConfig:     json.RawMessage(`{"secondsPerHour":3600,"requiredMachineType":"PACKING"}`),
			DSLExpression:        `IF(@machine_type <> "PACKING", 0, IF(AND(ISNUMBER(@packing_ct), ISNUMBER(@packing_mp)), @quantity * @packing_ct * @packing_mp / 3600, 0))`,
			DefaultDSLExpression: `IF(@machine_type <> "PACKING", 0, IF(AND(ISNUMBER(@packing_ct), ISNUMBER(@packing_mp)), @quantity * @packing_ct * @packing_mp / 3600, 0))`,
			UpdatedAt:            now,
		},
		{
			RuleKey:              "prepare_loading_hours",
			Label:                "Prepare Loading Hours (MH)",
			Description:          "Menghitung jam persiapan packing berdasarkan Quantity, Prepare CT, dan Prepare MP.",
			Category:             "loading",
			ActiveMode:           ModeStructured,
			StructuredConfig:     json.RawMessage(`{"secondsPerHour":3600,"requiredMachineType":"PACKING"}`),
			DSLExpression:        `IF(@machine_type <> "PACKING", 0, IF(AND(ISNUMBER(@prepare_ct), ISNUMBER(@prepare_mp)), @quantity * @prepare_ct * @prepare_mp / 3600, 0))`,
			DefaultDSLExpression: `IF(@machine_type <> "PACKING", 0, IF(AND(ISNUMBER(@prepare_ct), ISNUMBER(@prepare_mp)), @quantity * @prepare_ct * @prepare_mp / 3600, 0))`,
			UpdatedAt:            now,
		},
		{
			RuleKey:              "production_loading_hours",
			Label:                "Production Loading Hours (MH)",
			Description:          "Menghitung jam proses produksi berdasarkan Cycle, Final Production CT, dan Final Production MP.",
			Category:             "loading",
			ActiveMode:           ModeStructured,
			StructuredConfig:     json.RawMessage(`{"secondsPerHour":3600,"requiredMachineType":"PROSES"}`),
			DSLExpression:        `IF(@machine_type <> "PROSES", 0, @production_cycle * @production_ct * @production_mp / 3600)`,
			DefaultDSLExpression: `IF(@machine_type <> "PROSES", 0, @production_cycle * @production_ct * @production_mp / 3600)`,
			UpdatedAt:            now,
		},
		{
			RuleKey:              "pouring_loading_hours",
			Label:                "Pouring Loading Hours (MH)",
			Description:          "Menghitung total jam penuangan PVA/Filler dan Drum/Sisa/Repro.",
			Category:             "loading",
			ActiveMode:           ModeStructured,
			StructuredConfig:     json.RawMessage(`{"secondsPerHour":3600,"requiredMachineType":"PROSES"}`),
			DSLExpression:        `IF(@machine_type <> "PROSES", 0, @pva_pouring_hours + @drum_pouring_hours)`,
			DefaultDSLExpression: `IF(@machine_type <> "PROSES", 0, @pva_pouring_hours + @drum_pouring_hours)`,
			UpdatedAt:            now,
		},
		{
			RuleKey:              "spray_loading_hours",
			Label:                "Spray Loading Hours (MH)",
			Description:          "Menghitung jam semprot reaktor berdasarkan Spray CT, Spray MP, dan Cycle.",
			Category:             "loading",
			ActiveMode:           ModeStructured,
			StructuredConfig:     json.RawMessage(`{"secondsPerHour":3600,"requiredMachineType":"PROSES"}`),
			DSLExpression:        `IF(@machine_type <> "PROSES", 0, @spray_ct * @spray_mp * @production_cycle / 3600)`,
			DefaultDSLExpression: `IF(@machine_type <> "PROSES", 0, @spray_ct * @spray_mp * @production_cycle / 3600)`,
			UpdatedAt:            now,
		},
		{
			RuleKey:              "whe_percent",
			Label:                "Working Hours Efficiency (%)",
			Description:          "Rasio Total Loading Hours terhadap Available Working Hours dalam persen.",
			Category:             "kpi",
			ActiveMode:           ModeStructured,
			StructuredConfig:     json.RawMessage(`{"targetPercent":100,"overloadThresholdPercent":100}`),
			DSLExpression:        `IF(@available_working_hours <= 0, 0, @total_loading_hours / @available_working_hours * 100)`,
			DefaultDSLExpression: `IF(@available_working_hours <= 0, 0, @total_loading_hours / @available_working_hours * 100)`,
			UpdatedAt:            now,
		},
		{
			RuleKey:              "productivity_index",
			Label:                "Productivity Index (Kg/MH)",
			Description:          "Rasio Tonnage terhadap Available Working Hours.",
			Category:             "kpi",
			ActiveMode:           ModeStructured,
			StructuredConfig:     json.RawMessage(`{"basis":"actual_material_input"}`),
			DSLExpression:        `IF(@available_working_hours <= 0, 0, @actual_material_input / @available_working_hours)`,
			DefaultDSLExpression: `IF(@available_working_hours <= 0, 0, @actual_material_input / @available_working_hours)`,
			UpdatedAt:            now,
		},
		{
			RuleKey:              "production_achievement",
			Label:                "Production Achievement (%)",
			Description:          "Persentase pencapaian Actual Output (COMPLETE) terhadap Planning Tonnage.",
			Category:             "kpi",
			ActiveMode:           ModeStructured,
			StructuredConfig:     json.RawMessage(`{"requireCompleteStatus":true}`),
			DSLExpression:        `IF(@planning_tonnage <= 0, 0, @actual_output / @planning_tonnage * 100)`,
			DefaultDSLExpression: `IF(@planning_tonnage <= 0, 0, @actual_output / @planning_tonnage * 100)`,
			UpdatedAt:            now,
		},
	}
}

type InMemoryRepository struct {
	mu    sync.RWMutex
	rules map[string]FormulaRule
}

func NewInMemoryRepository() *InMemoryRepository {
	m := make(map[string]FormulaRule)
	for _, r := range DefaultRules() {
		m[r.RuleKey] = r
	}
	return &InMemoryRepository{rules: m}
}

func (r *InMemoryRepository) ListRules(_ context.Context) ([]FormulaRule, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]FormulaRule, 0, len(r.rules))
	for _, v := range r.rules {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RuleKey < out[j].RuleKey })
	return out, nil
}

func (r *InMemoryRepository) GetRule(_ context.Context, key string) (FormulaRule, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.rules[key]
	if !ok {
		return FormulaRule{}, fmt.Errorf("formula rule %q not found", key)
	}
	return v, nil
}

func (r *InMemoryRepository) UpdateRule(_ context.Context, key string, req UpdateRuleRequest, _ *uuid.UUID) (FormulaRule, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.rules[key]
	if !ok {
		return FormulaRule{}, fmt.Errorf("formula rule %q not found", key)
	}
	v.ActiveMode = req.ActiveMode
	v.StructuredConfig = req.StructuredConfig
	if req.DSLExpression != "" {
		v.DSLExpression = req.DSLExpression
	}
	v.UpdatedAt = time.Now().UTC()
	r.rules[key] = v
	return v, nil
}

type PgRepository struct {
	pool *pgxpool.Pool
}

func NewPgRepository(pool *pgxpool.Pool) *PgRepository {
	return &PgRepository{pool: pool}
}

func (r *PgRepository) ListRules(ctx context.Context) ([]FormulaRule, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT rule_key, label, description, category, active_mode, structured_config, dsl_expression, default_dsl_expression, updated_at
		FROM formula_rules
		ORDER BY category, rule_key
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []FormulaRule
	for rows.Next() {
		var item FormulaRule
		if err := rows.Scan(
			&item.RuleKey, &item.Label, &item.Description, &item.Category,
			&item.ActiveMode, &item.StructuredConfig, &item.DSLExpression,
			&item.DefaultDSLExpression, &item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *PgRepository) GetRule(ctx context.Context, key string) (FormulaRule, error) {
	var item FormulaRule
	err := r.pool.QueryRow(ctx, `
		SELECT rule_key, label, description, category, active_mode, structured_config, dsl_expression, default_dsl_expression, updated_at
		FROM formula_rules
		WHERE rule_key = $1
	`, key).Scan(
		&item.RuleKey, &item.Label, &item.Description, &item.Category,
		&item.ActiveMode, &item.StructuredConfig, &item.DSLExpression,
		&item.DefaultDSLExpression, &item.UpdatedAt,
	)
	return item, err
}

func (r *PgRepository) UpdateRule(ctx context.Context, key string, req UpdateRuleRequest, userID *uuid.UUID) (FormulaRule, error) {
	var item FormulaRule
	err := r.pool.QueryRow(ctx, `
		UPDATE formula_rules
		SET active_mode = $2,
			structured_config = $3,
			dsl_expression = COALESCE(NULLIF($4, ''), dsl_expression),
			updated_by = $5,
			updated_at = NOW()
		WHERE rule_key = $1
		RETURNING rule_key, label, description, category, active_mode, structured_config, dsl_expression, default_dsl_expression, updated_at
	`, key, req.ActiveMode, req.StructuredConfig, req.DSLExpression, userID).Scan(
		&item.RuleKey, &item.Label, &item.Description, &item.Category,
		&item.ActiveMode, &item.StructuredConfig, &item.DSLExpression,
		&item.DefaultDSLExpression, &item.UpdatedAt,
	)
	return item, err
}
