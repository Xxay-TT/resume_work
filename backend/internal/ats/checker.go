package ats

import (
	"fmt"
	"math"
	"regexp"
	"strings"

	"resume-agent/backend/internal/model"
)

var weakVerbs = []string{"负责", "参与", "协助", "了解", "熟悉"}

func Check(version *model.ResumeVersion, jd *model.JobDescription, tmpl *model.ResumeTemplate) model.ATSCheckResult {
	content := version.ContentJSON
	keywords := jdKeywords(jd)
	if len(keywords) == 0 {
		keywords = genericKeywords(content)
	}
	coverage := keywordCoverage(content, keywords)
	formatRisks := checkFormat(content, tmpl)
	contentRisks := checkContent(content, keywords)
	score := score(content, coverage, formatRisks, contentRisks)
	return model.ATSCheckResult{
		ResumeVersionID: version.ID,
		Score:           score,
		KeywordCoverage: coverage,
		FormatRisks:     formatRisks,
		ContentRisks:    contentRisks,
		Suggestions:     suggestions(formatRisks, contentRisks, coverage),
	}
}

func jdKeywords(jd *model.JobDescription) []string {
	if jd == nil {
		return nil
	}
	var out []string
	for _, key := range []string{"keywords", "requiredSkills", "preferredSkills"} {
		out = append(out, stringSlice(jd.ParsedJSON[key])...)
	}
	if len(out) == 0 {
		out = extractTerms(jd.RawText)
	}
	return unique(out)
}

func genericKeywords(content model.ResumeContent) []string {
	var values []string
	for _, group := range content.Skills {
		values = append(values, group.Items...)
	}
	for _, p := range content.Projects {
		values = append(values, p.TechStack...)
	}
	values = append(values, extractTerms(content.Summary)...)
	return unique(values)
}

func keywordCoverage(content model.ResumeContent, keywords []string) model.KeywordCoverage {
	text := strings.ToLower(flatten(content))
	missing := make([]string, 0)
	matched := 0
	for _, keyword := range keywords {
		kw := strings.TrimSpace(keyword)
		if kw == "" {
			continue
		}
		if strings.Contains(text, strings.ToLower(kw)) {
			matched++
		} else {
			missing = append(missing, kw)
		}
	}
	total := matched + len(missing)
	rate := 1.0
	if total > 0 {
		rate = float64(matched) / float64(total)
	}
	return model.KeywordCoverage{Total: total, Matched: matched, Missing: missing, CoverageRate: round(rate)}
}

func checkFormat(content model.ResumeContent, tmpl *model.ResumeTemplate) []model.ATSRisk {
	var risks []model.ATSRisk
	if content.Basic.Email == "" {
		risks = append(risks, risk("high", "contact", "缺少邮箱", "建议补充常用邮箱，便于 ATS 和招聘方识别联系方式"))
	}
	if content.Basic.Phone == "" {
		risks = append(risks, risk("high", "contact", "缺少电话", "建议补充手机号或其他可靠联系方式"))
	}
	if content.Basic.GitHub == "" && content.Basic.LinkedIn == "" && content.Basic.Website == "" {
		risks = append(risks, risk("medium", "contact", "缺少技术链接", "技术岗位建议补充 GitHub、LinkedIn 或技术博客链接"))
	}
	if len(content.Experiences) == 0 {
		risks = append(risks, risk("medium", "structure", "缺少工作经历", "如果没有正式经历，可补充实习、项目或开源贡献中的职责和成果"))
	}
	if bulletCount(content) < 4 {
		risks = append(risks, risk("medium", "structure", "项目或经历 bullet 数量偏少", "建议用条目化方式呈现职责、行动和结果"))
	}
	if hasLongParagraph(content) {
		risks = append(risks, risk("medium", "readability", "存在过长段落", "建议拆分为短句或 bullet，提升 ATS 解析和人工扫读效率"))
	}
	if tmpl != nil && !tmpl.ATSFriendly {
		risks = append(risks, risk("medium", "layout", "当前模板 ATS 友好度较低", "建议优先使用单栏、少装饰、无表格图片的模板"))
	}
	return risks
}

func checkContent(content model.ResumeContent, keywords []string) []model.ATSRisk {
	var risks []model.ATSRisk
	if len(content.Skills) == 0 {
		risks = append(risks, risk("high", "skills", "缺少技能模块", "建议按语言、框架、数据库、中间件、工具分组列出技能"))
	}
	if summaryTooGeneric(content.Summary) {
		risks = append(risks, risk("medium", "summary", "个人总结偏泛", "建议加入目标岗位关键词、核心技术栈和可验证成果"))
	}
	if !hasQuantifiedResult(content) {
		risks = append(risks, risk("medium", "impact", "缺少量化表达", "建议补充 QPS、延迟、转化率、成本、规模、准确率等真实指标"))
	}
	if weakVerbRatio(content) > 0.6 {
		risks = append(risks, risk("low", "wording", "动词表达偏弱", "建议使用设计、实现、优化、主导、落地、提升等更具体的行动表达"))
	}
	for _, p := range content.Projects {
		if len(p.TechStack) == 0 {
			risks = append(risks, risk("medium", "project", "项目经历缺少技术栈", "建议为每个项目补充核心技术栈，方便 ATS 命中岗位关键词"))
			break
		}
	}
	if len(keywords) > 0 && keywordCoverage(content, keywords).CoverageRate < 0.45 {
		risks = append(risks, risk("high", "keyword", "与目标岗位关键词匹配不足", "建议优先补齐真实具备的岗位关键词和相关项目证据"))
	}
	return risks
}

func score(content model.ResumeContent, coverage model.KeywordCoverage, formatRisks, contentRisks []model.ATSRisk) float64 {
	basic := 0.0
	if content.Basic.Email != "" {
		basic += 5
	}
	if content.Basic.Phone != "" {
		basic += 5
	}
	if content.Basic.Name != "" {
		basic += 3
	}
	if content.Basic.Location != "" || content.Basic.GitHub != "" || content.Basic.LinkedIn != "" || content.Basic.Website != "" {
		basic += 2
	}
	keyword := coverage.CoverageRate * 30
	experience := 8.0
	if len(content.Experiences) > 0 {
		experience += 7
	}
	if bulletCount(content) >= 6 {
		experience += 5
	}
	if hasQuantifiedResult(content) {
		experience += 5
	}
	projectSkill := 0.0
	if len(content.Projects) > 0 {
		projectSkill += 8
	}
	if len(content.Skills) > 0 {
		projectSkill += 7
	}
	if projectTechCoverage(content) {
		projectSkill += 5
	}
	format := 10.0 - float64(len(formatRisks))*2.5
	if format < 0 {
		format = 0
	}
	total := basic + keyword + math.Min(experience, 25) + math.Min(projectSkill, 20) + format
	for _, r := range contentRisks {
		if r.Level == "high" {
			total -= 4
		} else if r.Level == "medium" {
			total -= 2
		}
	}
	if total < 0 {
		total = 0
	}
	if total > 100 {
		total = 100
	}
	return math.Round(total)
}

func suggestions(formatRisks, contentRisks []model.ATSRisk, coverage model.KeywordCoverage) []string {
	var out []string
	if coverage.Total > 0 && coverage.CoverageRate < 0.7 {
		out = append(out, "优先补齐真实具备但尚未体现的目标岗位关键词。")
	}
	for _, item := range append(formatRisks, contentRisks...) {
		if item.Suggestion != "" {
			out = append(out, item.Suggestion)
		}
	}
	return unique(out)
}

func risk(level, category, message, suggestion string) model.ATSRisk {
	return model.ATSRisk{Level: level, Category: category, Message: message, Suggestion: suggestion}
}

func flatten(content model.ResumeContent) string {
	var b strings.Builder
	b.WriteString(content.Basic.Name + " " + content.Basic.Email + " " + content.Basic.Phone + " " + content.Summary + " ")
	for _, group := range content.Skills {
		b.WriteString(group.Category + " " + strings.Join(group.Items, " ") + " ")
	}
	for _, exp := range content.Experiences {
		b.WriteString(exp.Company + " " + exp.Title + " " + strings.Join(exp.Bullets, " ") + " ")
	}
	for _, p := range content.Projects {
		b.WriteString(p.Name + " " + p.Role + " " + strings.Join(p.TechStack, " ") + " " + strings.Join(p.Bullets, " ") + " ")
	}
	for _, edu := range content.Education {
		b.WriteString(edu.School + " " + edu.Degree + " " + edu.Major + " " + strings.Join(edu.Bullets, " ") + " ")
	}
	return b.String()
}

func bulletCount(content model.ResumeContent) int {
	total := 0
	for _, exp := range content.Experiences {
		total += len(exp.Bullets)
	}
	for _, p := range content.Projects {
		total += len(p.Bullets)
	}
	return total
}

func hasLongParagraph(content model.ResumeContent) bool {
	return len([]rune(content.Summary)) > 260
}

func hasQuantifiedResult(content model.ResumeContent) bool {
	re := regexp.MustCompile(`\d+(\.\d+)?\s*(%|ms|s|秒|分钟|QPS|TPS|万|千|人|次|个|\+)`)
	return re.MatchString(flatten(content))
}

func weakVerbRatio(content model.ResumeContent) float64 {
	bullets := []string{}
	for _, exp := range content.Experiences {
		bullets = append(bullets, exp.Bullets...)
	}
	for _, p := range content.Projects {
		bullets = append(bullets, p.Bullets...)
	}
	if len(bullets) == 0 {
		return 0
	}
	weak := 0
	for _, b := range bullets {
		for _, verb := range weakVerbs {
			if strings.HasPrefix(strings.TrimSpace(b), verb) {
				weak++
				break
			}
		}
	}
	return float64(weak) / float64(len(bullets))
}

func projectTechCoverage(content model.ResumeContent) bool {
	if len(content.Projects) == 0 {
		return false
	}
	for _, p := range content.Projects {
		if len(p.TechStack) == 0 {
			return false
		}
	}
	return true
}

func summaryTooGeneric(summary string) bool {
	summary = strings.TrimSpace(summary)
	return summary == "" || len([]rune(summary)) < 40
}

func extractTerms(text string) []string {
	re := regexp.MustCompile(`[A-Za-z][A-Za-z0-9+.#/-]{1,}|[\p{Han}]{2,}`)
	return unique(re.FindAllString(text, -1))
}

func stringSlice(value any) []string {
	switch v := value.(type) {
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			out = append(out, strings.TrimSpace(toString(item)))
		}
		return out
	case []string:
		return v
	case string:
		return []string{v}
	default:
		return nil
	}
}

func toString(value any) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

func unique(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		key := strings.ToLower(value)
		if !seen[key] {
			seen[key] = true
			out = append(out, value)
		}
	}
	return out
}

func round(value float64) float64 {
	return math.Round(value*100) / 100
}
