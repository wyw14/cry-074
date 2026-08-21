package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type CampaignState string

const (
	CampaignDraft     CampaignState = "draft"
	CampaignReview    CampaignState = "review"
	CampaignReturned  CampaignState = "returned"
	CampaignFinalized CampaignState = "finalized"
	CampaignWithdrawn CampaignState = "withdrawn"
	CampaignArchived  CampaignState = "archived"
)

type ChannelSpec struct {
	ChannelCode      string            `json:"channel_code"`
	DisplayName      string            `json:"display_name"`
	RequiredAssets   []string          `json:"required_assets"`
	RequiredCopy     []string          `json:"required_copy"`
	AllowedFormats   []string          `json:"allowed_formats"`
	CopyLimits       map[string]int    `json:"copy_limits"`
	Dimensions       []DimensionSpec   `json:"dimensions"`
	MetadataDefaults map[string]string `json:"metadata_defaults"`
}

type DimensionSpec struct {
	Code   string `json:"code"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Label  string `json:"label"`
}

func (d DimensionSpec) Validate() error {
	if NormalizeCode(d.Code) == "" || d.Width <= 0 || d.Height <= 0 {
		return NewValidationError("INVALID_DIMENSION", "尺寸规格无效", FieldViolation{Field: "dimensions", Message: "编码、宽度和高度必须有效"})
	}
	return nil
}

func (s ChannelSpec) Validate() error {
	if NormalizeCode(s.ChannelCode) == "" || strings.TrimSpace(s.DisplayName) == "" {
		return NewValidationError("INVALID_CHANNEL", "渠道信息不完整", FieldViolation{Field: "channel", Message: "渠道编码和名称不能为空"})
	}
	if len(s.Dimensions) == 0 {
		return NewValidationError("MISSING_DIMENSIONS", "渠道至少需要一个尺寸", FieldViolation{Field: "dimensions", Message: "不能为空"})
	}
	seen := map[string]struct{}{}
	for _, dimension := range s.Dimensions {
		if err := dimension.Validate(); err != nil {
			return err
		}
		code := NormalizeCode(dimension.Code)
		if _, exists := seen[code]; exists {
			return fmt.Errorf("%w: duplicate dimension %s", ErrConflict, code)
		}
		seen[code] = struct{}{}
	}
	return nil
}

type Campaign struct {
	ID              string                  `json:"id"`
	Code            string                  `json:"code"`
	Name            string                  `json:"name"`
	Description     string                  `json:"description"`
	State           CampaignState           `json:"state"`
	Window          TimeWindow              `json:"window"`
	Channels        []ChannelSpec           `json:"channels"`
	Variants        map[string]ContentDraft `json:"variants"`
	TemplateID      string                  `json:"template_id"`
	ParentVersionID string                  `json:"parent_version_id,omitempty"`
	Revision        int64                   `json:"revision"`
	CreatedBy       string                  `json:"created_by"`
	UpdatedBy       string                  `json:"updated_by"`
	CreatedAt       time.Time               `json:"created_at"`
	UpdatedAt       time.Time               `json:"updated_at"`
	FinalizedAt     *time.Time              `json:"finalized_at,omitempty"`
}

func (c Campaign) ValidateForCreate() error {
	var violations []FieldViolation
	if NormalizeCode(c.Code) == "" {
		violations = append(violations, FieldViolation{Field: "code", Message: "专题编码不能为空"})
	}
	if strings.TrimSpace(c.Name) == "" {
		violations = append(violations, FieldViolation{Field: "name", Message: "专题名称不能为空"})
	}
	if err := c.Window.Validate(); err != nil {
		violations = append(violations, FieldViolation{Field: "window", Message: "发布时间窗口无效"})
	}
	if len(c.Channels) == 0 {
		violations = append(violations, FieldViolation{Field: "channels", Message: "至少选择一个渠道"})
	}
	seen := map[string]struct{}{}
	for _, channel := range c.Channels {
		if err := channel.Validate(); err != nil {
			violations = append(violations, FieldViolation{Field: "channels", Message: err.Error()})
		}
		code := NormalizeCode(channel.ChannelCode)
		if _, exists := seen[code]; exists {
			violations = append(violations, FieldViolation{Field: "channels", Message: "渠道编码重复"})
		}
		seen[code] = struct{}{}
	}
	if len(violations) > 0 {
		return NewValidationError("INVALID_CAMPAIGN", "专题数据不完整", violations...)
	}
	return nil
}

func (c Campaign) Channel(code string) (ChannelSpec, bool) {
	wanted := NormalizeCode(code)
	for _, item := range c.Channels {
		if NormalizeCode(item.ChannelCode) == wanted {
			return item, true
		}
	}
	return ChannelSpec{}, false
}

func (c Campaign) SortedChannelCodes() []string {
	codes := make([]string, 0, len(c.Channels))
	for _, item := range c.Channels {
		codes = append(codes, NormalizeCode(item.ChannelCode))
	}
	sort.Strings(codes)
	return codes
}

func (c Campaign) IsEditable() bool {
	return c.State == CampaignDraft || c.State == CampaignReturned || c.State == CampaignWithdrawn
}

func (c Campaign) Clone() Campaign {
	clone := c
	clone.Channels = append([]ChannelSpec(nil), c.Channels...)
	clone.Variants = make(map[string]ContentDraft, len(c.Variants))
	for key, value := range c.Variants {
		clone.Variants[key] = value.Clone()
	}
	return clone
}
