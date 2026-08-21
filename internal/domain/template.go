package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type TemplateVariable struct {
	Name         string `json:"name"`
	DefaultValue string `json:"default_value"`
	Required     bool   `json:"required"`
	MaxLength    int    `json:"max_length"`
}

type TemplateRegion struct {
	ID          string  `json:"id"`
	Kind        string  `json:"kind"`
	X           float64 `json:"x"`
	Y           float64 `json:"y"`
	Width       float64 `json:"width"`
	Height      float64 `json:"height"`
	Locked      bool    `json:"locked"`
	AssetRole   string  `json:"asset_role,omitempty"`
	VariableRef string  `json:"variable_ref,omitempty"`
}

type CampaignTemplate struct {
	ID             string             `json:"id"`
	Name           string             `json:"name"`
	Version        int                `json:"version"`
	Variables      []TemplateVariable `json:"variables"`
	Regions        []TemplateRegion   `json:"regions"`
	ReferencedIDs  []string           `json:"referenced_asset_ids"`
	SupportedSizes []string           `json:"supported_sizes"`
	Archived       bool               `json:"archived"`
	CreatedAt      time.Time          `json:"created_at"`
}

func (t CampaignTemplate) Validate() error {
	if strings.TrimSpace(t.Name) == "" || t.Version <= 0 {
		return NewValidationError("INVALID_TEMPLATE", "模板名称或版本无效")
	}
	variables := map[string]TemplateVariable{}
	for _, variable := range t.Variables {
		name := NormalizeCode(variable.Name)
		if name == "" || variable.MaxLength < 0 {
			return NewValidationError("INVALID_TEMPLATE_VARIABLE", "模板变量无效")
		}
		if _, exists := variables[name]; exists {
			return fmt.Errorf("%w: duplicate template variable %s", ErrConflict, name)
		}
		variables[name] = variable
	}
	for _, region := range t.Regions {
		if region.ID == "" || region.Width <= 0 || region.Height <= 0 || region.X < 0 || region.Y < 0 {
			return NewValidationError("INVALID_TEMPLATE_REGION", "模板区域坐标无效")
		}
		if region.VariableRef != "" {
			if _, exists := variables[NormalizeCode(region.VariableRef)]; !exists {
				return NewValidationError("UNKNOWN_TEMPLATE_VARIABLE", "模板区域引用了不存在的变量")
			}
		}
	}
	return nil
}

func (t CampaignTemplate) Render(values map[string]string) (map[string]string, error) {
	result := make(map[string]string, len(t.Variables))
	for _, variable := range t.Variables {
		name := NormalizeCode(variable.Name)
		value, ok := values[name]
		if !ok {
			value = variable.DefaultValue
		}
		value = strings.TrimSpace(value)
		if variable.Required && value == "" {
			return nil, NewValidationError("MISSING_TEMPLATE_VARIABLE", "模板变量缺失", FieldViolation{Field: name, Message: "不能为空"})
		}
		if variable.MaxLength > 0 && len([]rune(value)) > variable.MaxLength {
			return nil, NewValidationError("TEMPLATE_VARIABLE_TOO_LONG", "模板变量超过长度限制", FieldViolation{Field: name, Message: fmt.Sprintf("最多 %d 个字符", variable.MaxLength)})
		}
		result[name] = value
	}
	return result, nil
}

func (t CampaignTemplate) LockedRegionIDs() []string {
	ids := make([]string, 0)
	for _, region := range t.Regions {
		if region.Locked {
			ids = append(ids, region.ID)
		}
	}
	sort.Strings(ids)
	return ids
}
