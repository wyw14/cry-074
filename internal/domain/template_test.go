package domain_test

import (
	"testing"

	"github.com/wyw14/cry-074/internal/domain"
)

func TestTemplateRenderAppliesDefaultsAndLimits(t *testing.T) {
	template := domain.CampaignTemplate{Name: "发布模板", Version: 1, Variables: []domain.TemplateVariable{
		{Name: "headline", Required: true, MaxLength: 6},
		{Name: "subtitle", DefaultValue: "默认副标题", MaxLength: 12},
	}}
	values, err := template.Render(map[string]string{"headline": "新品上线"})
	if err != nil {
		t.Fatalf("render template: %v", err)
	}
	if values["subtitle"] != "默认副标题" {
		t.Fatalf("unexpected default: %q", values["subtitle"])
	}
	if _, err := template.Render(map[string]string{"headline": "这个标题明显超过限制"}); err == nil {
		t.Fatal("expected max length validation")
	}
}

func TestTemplateRejectsUnknownVariableRegion(t *testing.T) {
	template := domain.CampaignTemplate{Name: "发布模板", Version: 1, Regions: []domain.TemplateRegion{{ID: "title", Width: 10, Height: 10, VariableRef: "missing"}}}
	if err := template.Validate(); err == nil {
		t.Fatal("expected unknown variable validation")
	}
}
