package domain

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

type VersionSnapshot struct {
	ID             string          `json:"id"`
	CampaignID     string          `json:"campaign_id"`
	Revision       int64           `json:"revision"`
	ParentID       string          `json:"parent_id,omitempty"`
	Reason         string          `json:"reason"`
	Campaign       json.RawMessage `json:"campaign"`
	Checksum       string          `json:"checksum"`
	CreatedBy      string          `json:"created_by"`
	CreatedAt      time.Time       `json:"created_at"`
	RestoredFromID string          `json:"restored_from_id,omitempty"`
}

func NewVersionSnapshot(campaign Campaign, reason, actorID, checksum string, at time.Time) (VersionSnapshot, error) {
	payload, err := json.Marshal(campaign.Clone())
	if err != nil {
		return VersionSnapshot{}, fmt.Errorf("marshal campaign snapshot: %w", err)
	}
	return VersionSnapshot{
		ID:         NewID("version"),
		CampaignID: campaign.ID,
		Revision:   campaign.Revision,
		ParentID:   campaign.ParentVersionID,
		Reason:     reason,
		Campaign:   payload,
		Checksum:   checksum,
		CreatedBy:  actorID,
		CreatedAt:  at,
	}, nil
}

func (s VersionSnapshot) DecodeCampaign() (Campaign, error) {
	var campaign Campaign
	if err := json.Unmarshal(s.Campaign, &campaign); err != nil {
		return Campaign{}, fmt.Errorf("decode campaign snapshot: %w", err)
	}
	return campaign, nil
}

type VersionDifference struct {
	Path   string `json:"path"`
	Before string `json:"before"`
	After  string `json:"after"`
}

func CompareCampaignVersions(left, right Campaign) []VersionDifference {
	differences := make([]VersionDifference, 0)
	if left.Name != right.Name {
		differences = append(differences, VersionDifference{Path: "name", Before: left.Name, After: right.Name})
	}
	if left.State != right.State {
		differences = append(differences, VersionDifference{Path: "state", Before: string(left.State), After: string(right.State)})
	}
	if !left.Window.StartsAt.Equal(right.Window.StartsAt) {
		differences = append(differences, VersionDifference{Path: "window.starts_at", Before: left.Window.StartsAt.Format(time.RFC3339), After: right.Window.StartsAt.Format(time.RFC3339)})
	}
	if !left.Window.EndsAt.Equal(right.Window.EndsAt) {
		differences = append(differences, VersionDifference{Path: "window.ends_at", Before: left.Window.EndsAt.Format(time.RFC3339), After: right.Window.EndsAt.Format(time.RFC3339)})
	}
	keys := map[string]struct{}{}
	for key := range left.Variants {
		keys[key] = struct{}{}
	}
	for key := range right.Variants {
		keys[key] = struct{}{}
	}
	for key := range keys {
		for _, item := range CompareDrafts(left.Variants[key], right.Variants[key]) {
			differences = append(differences, VersionDifference{Path: "variants." + key + "." + item.Path, Before: item.BaseValue, After: item.OtherValue})
		}
	}
	sort.Slice(differences, func(i, j int) bool { return differences[i].Path < differences[j].Path })
	return differences
}
