package domain

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

type SensitiveTerm struct {
	Term        string `json:"term"`
	Replacement string `json:"replacement,omitempty"`
	Severity    string `json:"severity"`
}

type CopyPolicy struct {
	ChannelCode string            `json:"channel_code"`
	FieldLimits map[string]int    `json:"field_limits"`
	Terms       []SensitiveTerm   `json:"terms"`
	Patterns    map[string]string `json:"patterns"`
}

type CopyViolation struct {
	DraftKey string `json:"draft_key"`
	Field    string `json:"field"`
	Code     string `json:"code"`
	Detail   string `json:"detail"`
}

func (p CopyPolicy) ValidateDraft(draft ContentDraft) []CopyViolation {
	violations := make([]CopyViolation, 0)
	for field, value := range draft.CopyFields {
		if limit := p.FieldLimits[field]; limit > 0 && len([]rune(value)) > limit {
			violations = append(violations, CopyViolation{DraftKey: draft.Key(), Field: field, Code: "COPY_TOO_LONG", Detail: fmt.Sprintf("最多 %d 个字符", limit)})
		}
		lower := strings.ToLower(value)
		for _, term := range p.Terms {
			if strings.Contains(lower, strings.ToLower(term.Term)) {
				violations = append(violations, CopyViolation{DraftKey: draft.Key(), Field: field, Code: "SENSITIVE_TERM", Detail: term.Term})
			}
		}
		for name, expression := range p.Patterns {
			pattern, err := regexp.Compile(expression)
			if err == nil && pattern.MatchString(value) {
				violations = append(violations, CopyViolation{DraftKey: draft.Key(), Field: field, Code: "PATTERN_" + strings.ToUpper(name), Detail: expression})
			}
		}
	}
	sort.Slice(violations, func(i, j int) bool {
		if violations[i].DraftKey == violations[j].DraftKey {
			return violations[i].Field < violations[j].Field
		}
		return violations[i].DraftKey < violations[j].DraftKey
	})
	return violations
}

type ReplacementRule struct {
	Find          string   `json:"find"`
	Replace       string   `json:"replace"`
	Fields        []string `json:"fields"`
	CaseSensitive bool     `json:"case_sensitive"`
}

func ApplyReplacement(value string, rule ReplacementRule) (string, int) {
	if rule.Find == "" {
		return value, 0
	}
	if rule.CaseSensitive {
		return strings.ReplaceAll(value, rule.Find, rule.Replace), strings.Count(value, rule.Find)
	}
	pattern := regexp.MustCompile(`(?i)` + regexp.QuoteMeta(rule.Find))
	indices := pattern.FindAllStringIndex(value, -1)
	return pattern.ReplaceAllString(value, rule.Replace), len(indices)
}
