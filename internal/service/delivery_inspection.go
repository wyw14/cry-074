package service

import (
	"context"
	"errors"
	"strings"

	"github.com/wyw14/cry-074/internal/domain"
)

type channelDelivery struct {
	channel domain.ChannelSpec
	drafts  []domain.ContentDraft
}

type deliveryInspection struct {
	campaign domain.Campaign
	channels []channelDelivery
	result   domain.ExportValidation
}

func (s *ExportService) Validate(ctx context.Context, task domain.ExportTask) (domain.ExportValidation, error) {
	inspection, err := s.inspectDelivery(ctx, task)
	if err != nil {
		return domain.ExportValidation{}, err
	}
	inspection.result.Sort()
	return inspection.result, nil
}

func (s *ExportService) inspectDelivery(ctx context.Context, task domain.ExportTask) (deliveryInspection, error) {
	campaign, err := s.store.GetCampaign(ctx, task.CampaignID)
	if err != nil {
		return deliveryInspection{}, err
	}
	inspection := deliveryInspection{
		campaign: campaign,
		channels: make([]channelDelivery, 0, len(task.Channels)),
		result:   domain.ExportValidation{CampaignID: campaign.ID, Issues: []domain.ResourceIssue{}, CheckedAt: s.clock.Now()},
	}
	if campaign.Revision != task.CampaignRev {
		inspection.result.Add(deliveryIssue("", "", "campaign_revision", "STALE_CAMPAIGN_REVISION", "专题已被修改，请重新创建导出任务"))
	}
	for _, requestedCode := range task.Channels {
		plan, issues, err := s.inspectChannel(ctx, campaign, requestedCode, task.Format)
		if err != nil {
			return deliveryInspection{}, err
		}
		inspection.channels = append(inspection.channels, plan)
		for _, issue := range issues {
			inspection.result.Add(issue)
		}
	}
	return inspection, nil
}

func (s *ExportService) inspectChannel(ctx context.Context, campaign domain.Campaign, code, format string) (channelDelivery, []domain.ResourceIssue, error) {
	channel, exists := campaign.Channel(code)
	if !exists {
		return channelDelivery{}, []domain.ResourceIssue{deliveryIssue(code, "", "channel", "UNKNOWN_CHANNEL", "专题未配置该渠道")}, nil
	}
	plan := channelDelivery{channel: channel, drafts: make([]domain.ContentDraft, 0, len(channel.Dimensions))}
	issues := make([]domain.ResourceIssue, 0)
	if format != "mixed" && !channelAcceptsFormat(channel, format) {
		issues = append(issues, deliveryIssue(code, "", "format", "FORMAT_NOT_ALLOWED", "渠道不支持该导出格式"))
	}
	for _, size := range channel.Dimensions {
		key := domain.DraftKey(channel.ChannelCode, size.Code)
		draft, ok := campaign.Variants[key]
		if !ok {
			issues = append(issues, deliveryIssue(code, key, "draft", "MISSING_DRAFT", "尺寸草稿缺失"))
			continue
		}
		plan.drafts = append(plan.drafts, draft)
		issues = append(issues, missingCopyIssues(channel, draft)...)
		assetIssues, err := s.unavailableAssetIssues(ctx, campaign, channel, draft)
		if err != nil {
			return channelDelivery{}, nil, err
		}
		issues = append(issues, assetIssues...)
	}
	return plan, issues, nil
}

func missingCopyIssues(channel domain.ChannelSpec, draft domain.ContentDraft) []domain.ResourceIssue {
	issues := make([]domain.ResourceIssue, 0)
	for _, field := range channel.RequiredCopy {
		if strings.TrimSpace(draft.CopyFields[field]) == "" {
			issues = append(issues, deliveryIssue(channel.ChannelCode, draft.Key(), "copy:"+field, "MISSING_COPY", "渠道必填文案缺失"))
		}
	}
	return issues
}

func (s *ExportService) unavailableAssetIssues(ctx context.Context, campaign domain.Campaign, channel domain.ChannelSpec, draft domain.ContentDraft) ([]domain.ResourceIssue, error) {
	issues := make([]domain.ResourceIssue, 0)
	for _, role := range channel.RequiredAssets {
		resource := "asset:" + role
		assetID := strings.TrimSpace(draft.AssetBindings[role])
		if assetID == "" {
			issues = append(issues, deliveryIssue(channel.ChannelCode, draft.Key(), resource, "MISSING_ASSET", "渠道必填素材缺失"))
			continue
		}
		asset, err := s.store.GetAsset(ctx, assetID)
		if errors.Is(err, domain.ErrNotFound) {
			issues = append(issues, deliveryIssue(channel.ChannelCode, draft.Key(), resource, "ASSET_NOT_FOUND", "素材记录不存在"))
			continue
		}
		if err != nil {
			return nil, err
		}
		if availabilityErr := asset.AvailableAt(campaign.Window.StartsAt, channel.ChannelCode); availabilityErr != nil {
			issues = append(issues, deliveryIssue(channel.ChannelCode, draft.Key(), resource, "ASSET_UNAVAILABLE", availabilityErr.Error()))
		}
	}
	return issues, nil
}

func deliveryIssue(channel, draft, resource, code, message string) domain.ResourceIssue {
	return domain.ResourceIssue{ChannelCode: channel, DraftKey: draft, Resource: resource, Code: code, Message: message}
}

func channelAcceptsFormat(channel domain.ChannelSpec, wanted string) bool {
	wanted = domain.NormalizeCode(wanted)
	for _, format := range channel.AllowedFormats {
		if domain.NormalizeCode(format) == wanted {
			return true
		}
	}
	return false
}
