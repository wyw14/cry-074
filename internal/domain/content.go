package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type RegionValue struct {
	RegionID string            `json:"region_id"`
	Style    map[string]string `json:"style,omitempty"`
	Text     string            `json:"text,omitempty"`
	AssetID  string            `json:"asset_id,omitempty"`
}

type ContentDraft struct {
	ID             string                 `json:"id"`
	CopyFields     map[string]string      `json:"copy_fields"`
	CampaignID     string                 `json:"campaign_id"`
	AssetBindings  map[string]string      `json:"asset_bindings"`
	ChannelCode    string                 `json:"channel_code"`
	Regions        map[string]RegionValue `json:"regions"`
	DimensionCode  string                 `json:"dimension_code"`
	Overrides      map[string]bool        `json:"overrides"`
	BasedOnDraftID string                 `json:"based_on_draft_id,omitempty"`
	Revision       int64                  `json:"revision"`
	UpdatedAt      time.Time              `json:"updated_at"`
	UpdatedBy      string                 `json:"updated_by"`
}

func DraftKey(channelCode, dimensionCode string) string {
	return NormalizeCode(channelCode) + ":" + NormalizeCode(dimensionCode)
}

func (d ContentDraft) Key() string { return DraftKey(d.ChannelCode, d.DimensionCode) }

func (d ContentDraft) Clone() ContentDraft {
	clone := d
	clone.CopyFields = cloneStringMap(d.CopyFields)
	clone.AssetBindings = cloneStringMap(d.AssetBindings)
	clone.Overrides = make(map[string]bool, len(d.Overrides))
	for key, value := range d.Overrides {
		clone.Overrides[key] = value
	}
	clone.Regions = make(map[string]RegionValue, len(d.Regions))
	for key, value := range d.Regions {
		value.Style = cloneStringMap(value.Style)
		clone.Regions[key] = value
	}
	return clone
}

func cloneStringMap(source map[string]string) map[string]string {
	clone := make(map[string]string, len(source))
	for key, value := range source {
		clone[key] = value
	}
	return clone
}

type ContentPatch struct {
	CopyFields    map[string]string      `json:"copy_fields"`
	AssetBindings map[string]string      `json:"asset_bindings"`
	Regions       map[string]RegionValue `json:"regions"`
}

func (d *ContentDraft) ApplyPatch(patch ContentPatch, lockedRegions map[string]struct{}) error {
	if d.CopyFields == nil {
		d.CopyFields = map[string]string{}
	}
	if d.AssetBindings == nil {
		d.AssetBindings = map[string]string{}
	}
	if d.Regions == nil {
		d.Regions = map[string]RegionValue{}
	}
	if d.Overrides == nil {
		d.Overrides = map[string]bool{}
	}
	for field, value := range patch.CopyFields {
		field = NormalizeCode(field)
		if field == "" {
			return NewValidationError("INVALID_COPY_FIELD", "文案字段名不能为空")
		}
		d.CopyFields[field] = value
		d.Overrides["copy:"+field] = true
	}
	for role, assetID := range patch.AssetBindings {
		role = NormalizeCode(role)
		if role == "" || strings.TrimSpace(assetID) == "" {
			return NewValidationError("INVALID_ASSET_BINDING", "素材绑定无效")
		}
		d.AssetBindings[role] = assetID
		d.Overrides["asset:"+role] = true
	}
	for regionID, value := range patch.Regions {
		if _, locked := lockedRegions[regionID]; locked {
			return fmt.Errorf("%w: region %s is locked", ErrForbidden, regionID)
		}
		value.RegionID = regionID
		d.Regions[regionID] = value
		d.Overrides["region:"+regionID] = true
	}
	return nil
}

type DraftDifference struct {
	Path       string `json:"path"`
	Overridden bool   `json:"overridden"`
	BaseValue  string `json:"base_value"`
	OtherValue string `json:"other_value"`
}

type draftCell struct {
	path       string
	value      string
	overridden bool
}

func draftCells(draft ContentDraft) []draftCell {
	cells := make([]draftCell, 0, len(draft.CopyFields)+len(draft.AssetBindings))
	for field, value := range draft.CopyFields {
		path := "copy:" + field
		cells = append(cells, draftCell{path: path, value: value, overridden: draft.Overrides[path]})
	}
	for role, value := range draft.AssetBindings {
		path := "asset:" + role
		cells = append(cells, draftCell{path: path, value: value, overridden: draft.Overrides[path]})
	}
	sort.Slice(cells, func(i, j int) bool { return cells[i].path < cells[j].path })
	return cells
}

func CompareDrafts(base, other ContentDraft) []DraftDifference {
	left, right := draftCells(base), draftCells(other)
	result := make([]DraftDifference, 0)
	for i, j := 0, 0; i < len(left) || j < len(right); {
		var before, after draftCell
		switch {
		case i == len(left):
			after = right[j]
			j++
		case j == len(right):
			before = left[i]
			i++
		case left[i].path == right[j].path:
			before, after = left[i], right[j]
			i++
			j++
		case left[i].path < right[j].path:
			before = left[i]
			i++
		default:
			after = right[j]
			j++
		}
		path := before.path
		if path == "" {
			path = after.path
		}
		if before.value != after.value {
			result = append(result, DraftDifference{
				Path: path, BaseValue: before.value, OtherValue: after.value, Overridden: after.overridden,
			})
		}
	}
	return result
}
