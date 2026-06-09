package template

import (
	"bytes"
	"html"
	"strings"

	"resume-agent/backend/internal/model"
)

func RenderHTML(version *model.ResumeVersion, tmpl *model.ResumeTemplate) string {
	accent := "#1f2937"
	if value, ok := tmpl.TemplateConfigJSON["accentColor"].(string); ok && value != "" {
		accent = value
	}
	content := version.ContentJSON

	var b bytes.Buffer
	b.WriteString(`<!doctype html><html><head><meta charset="utf-8"><style>`)
	b.WriteString(`body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI","Microsoft YaHei",Arial,sans-serif;color:#111827;line-height:1.55;margin:0;background:#f8fafc}`)
	b.WriteString(`.page{max-width:860px;margin:0 auto;background:#fff;padding:42px 52px;box-sizing:border-box}`)
	b.WriteString(`h1{font-size:30px;margin:0 0 8px;color:` + accent + `}h2{font-size:18px;border-bottom:1px solid #d1d5db;padding-bottom:6px;margin:26px 0 12px;color:` + accent + `}`)
	b.WriteString(`h3{font-size:15px;margin:16px 0 4px}.meta,.contact{color:#4b5563;font-size:13px}.summary{margin:0 0 12px}ul{margin:6px 0 12px 20px;padding:0}li{margin:4px 0}.skill{margin:5px 0}.tech{color:#374151;font-size:13px}`)
	if tmpl.ID == "tech-modern" {
		b.WriteString(`.skills{background:#eff6ff;padding:10px 14px;border-left:4px solid ` + accent + `}`)
	}
	if tmpl.ID == "business-clean" {
		b.WriteString(`h1,h2{color:#064e3b}.page{max-width:820px}`)
	}
	b.WriteString(`</style></head><body><main class="page">`)

	if content.Basic.Name != "" {
		b.WriteString("<h1>" + esc(content.Basic.Name) + "</h1>")
	}
	contacts := nonEmpty([]string{content.Basic.Email, content.Basic.Phone, content.Basic.Location, content.Basic.Website, content.Basic.GitHub, content.Basic.LinkedIn})
	if len(contacts) > 0 {
		b.WriteString(`<div class="contact">` + esc(strings.Join(contacts, " | ")) + `</div>`)
	}
	if content.Summary != "" {
		section(&b, "个人总结")
		b.WriteString(`<p class="summary">` + esc(content.Summary) + `</p>`)
	}
	if len(content.Skills) > 0 {
		section(&b, "技能")
		b.WriteString(`<div class="skills">`)
		for _, group := range content.Skills {
			if len(group.Items) > 0 {
				b.WriteString(`<div class="skill"><strong>` + esc(group.Category) + `：</strong>` + esc(strings.Join(group.Items, "、")) + `</div>`)
			}
		}
		b.WriteString(`</div>`)
	}
	if len(content.Experiences) > 0 {
		section(&b, "工作经历")
		for _, item := range content.Experiences {
			b.WriteString(`<h3>` + esc(strings.Join(nonEmpty([]string{item.Company, item.Title}), " | ")) + `</h3>`)
			meta(&b, item.StartDate, item.EndDate, item.Location)
			bullets(&b, item.Bullets)
		}
	}
	if len(content.Projects) > 0 {
		section(&b, "项目经历")
		for _, item := range content.Projects {
			b.WriteString(`<h3>` + esc(item.Name) + `</h3>`)
			meta(&b, item.StartDate, item.EndDate, item.Role)
			if len(item.TechStack) > 0 {
				b.WriteString(`<div class="tech"><strong>技术栈：</strong>` + esc(strings.Join(item.TechStack, "、")) + `</div>`)
			}
			bullets(&b, item.Bullets)
		}
	}
	if len(content.Education) > 0 {
		section(&b, "教育背景")
		for _, item := range content.Education {
			b.WriteString(`<h3>` + esc(strings.Join(nonEmpty([]string{item.School, item.Degree, item.Major}), " | ")) + `</h3>`)
			meta(&b, item.StartDate, item.EndDate, "")
			bullets(&b, item.Bullets)
		}
	}
	if len(content.Certificates) > 0 {
		section(&b, "证书与荣誉")
		b.WriteString("<ul>")
		for _, item := range content.Certificates {
			b.WriteString("<li>" + esc(strings.Join(nonEmpty([]string{item.Name, item.Issuer, item.Date}), " | ")) + "</li>")
		}
		b.WriteString("</ul>")
	}
	b.WriteString(`</main></body></html>`)
	return b.String()
}

func section(b *bytes.Buffer, title string) {
	b.WriteString("<h2>" + esc(title) + "</h2>")
}

func meta(b *bytes.Buffer, start, end, extra string) {
	parts := nonEmpty([]string{dateRange(start, end), extra})
	if len(parts) > 0 {
		b.WriteString(`<div class="meta">` + esc(strings.Join(parts, " | ")) + `</div>`)
	}
}

func bullets(b *bytes.Buffer, items []string) {
	if len(items) == 0 {
		return
	}
	b.WriteString("<ul>")
	for _, item := range items {
		if strings.TrimSpace(item) != "" {
			b.WriteString("<li>" + esc(item) + "</li>")
		}
	}
	b.WriteString("</ul>")
}

func esc(value string) string {
	return html.EscapeString(strings.TrimSpace(value))
}

func nonEmpty(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			result = append(result, value)
		}
	}
	return result
}

func dateRange(start, end string) string {
	start = strings.TrimSpace(start)
	end = strings.TrimSpace(end)
	if start == "" && end == "" {
		return ""
	}
	if start == "" {
		return end
	}
	if end == "" {
		end = "至今"
	}
	return start + " - " + end
}
