package export

import (
	"bytes"
	"fmt"
	"strings"

	"resume-agent/backend/internal/model"

	"github.com/jung-kurt/gofpdf"
)

type reportColors struct {
	primary   []int
	primaryBg []int
	green     []int
	greenBg   []int
	red       []int
	redBg     []int
	amber     []int
	amberBg   []int
	grayText  []int
	grayBg    []int
	border    []int
}

var defaultReportColors = reportColors{
	primary:   []int{31, 95, 140},
	primaryBg: []int{232, 243, 250},
	green:     []int{4, 120, 87},
	greenBg:   []int{232, 248, 241},
	red:       []int{185, 28, 28},
	redBg:     []int{254, 242, 242},
	amber:     []int{180, 83, 9},
	amberBg:   []int{255, 251, 235},
	grayText:  []int{71, 85, 105},
	grayBg:    []int{248, 250, 252},
	border:    []int{203, 213, 225},
}

func GenerateAnalysisReportPDF(task *model.AnalysisTask) ([]byte, error) {
	if task == nil || task.Result == nil {
		return nil, fmt.Errorf("analysis result is empty")
	}

	result := task.Result
	pdf := gofpdf.New("P", "mm", "A4", "")
	font := configureFont(pdf)
	colors := defaultReportColors

	pdf.SetTitle("简历分析报告", false)
	pdf.SetAuthor("Resume Agent", false)
	pdf.SetMargins(16, 14, 16)
	pdf.SetAutoPageBreak(true, 16)
	pdf.SetCompression(true)
	pdf.AliasNbPages("")
	pdf.SetFooterFunc(func() {
		pdf.SetY(-12)
		pdf.SetFont(font, "", 8)
		setTextColor(pdf, colors.grayText)
		pdf.CellFormat(0, 5, fmt.Sprintf("简历分析报告  ·  第 %d / {nb} 页", pdf.PageNo()), "", 0, "C", false, 0, "")
	})

	pdf.AddPage()
	drawReportCover(pdf, font, colors, task, result)
	drawExecutiveSummary(pdf, font, colors, result)
	drawKeywordSection(pdf, font, colors, result.KeywordAnalysis)
	drawSuggestionSections(pdf, font, colors, result.SectionSuggestions)
	drawMarkdownAppendix(pdf, font, colors, result.OptimizedResumeMarkdown)

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func drawReportCover(pdf *gofpdf.Fpdf, font string, colors reportColors, task *model.AnalysisTask, result *model.AnalysisResult) {
	setFillColor(pdf, colors.primary)
	pdf.Rect(0, 0, 210, 42, "F")

	pdf.SetXY(16, 11)
	pdf.SetFont(font, "B", 22)
	pdf.SetTextColor(255, 255, 255)
	pdf.Cell(0, 9, "简历分析报告")

	pdf.SetXY(16, 24)
	pdf.SetFont(font, "", 9)
	pdf.SetTextColor(219, 234, 254)
	pdf.Cell(0, 5, "岗位匹配度、关键词缺口、分模块优化建议与事实补充项")

	pdf.SetXY(154, 10)
	pdf.SetFillColor(255, 255, 255)
	pdf.Rect(154, 9, 34, 24, "F")
	setTextColor(pdf, colors.primary)
	pdf.SetFont(font, "B", 17)
	pdf.SetXY(156, 12)
	pdf.CellFormat(30, 8, fmt.Sprintf("%.0f", result.MatchReport.Score), "", 0, "C", false, 0, "")
	pdf.SetFont(font, "", 8)
	pdf.SetXY(156, 23)
	pdf.CellFormat(30, 5, "匹配分", "", 0, "C", false, 0, "")

	pdf.SetY(50)
	drawMetaGrid(pdf, font, colors, task)
}

func drawMetaGrid(pdf *gofpdf.Fpdf, font string, colors reportColors, task *model.AnalysisTask) {
	items := []struct {
		label string
		value string
	}{
		{"任务 ID", task.ID},
		{"状态", reportStatusText(task.Status)},
		{"运行类型", reportRunTypeText(task.RunType)},
	}
	if !task.CreatedAt.IsZero() {
		items = append(items, struct {
			label string
			value string
		}{"创建时间", task.CreatedAt.Format("2006-01-02 15:04:05")})
	}

	colW := 86.0
	for i, item := range items {
		if i%2 == 0 && i > 0 {
			pdf.Ln(13)
		}
		x := 16.0 + float64(i%2)*92
		y := pdf.GetY()
		setFillColor(pdf, colors.grayBg)
		setDrawColor(pdf, colors.border)
		pdf.Rect(x, y, colW, 10, "DF")
		pdf.SetXY(x+3, y+2)
		pdf.SetFont(font, "B", 8.5)
		setTextColor(pdf, colors.grayText)
		pdf.Cell(18, 5, item.label)
		pdf.SetFont(font, "", 8.5)
		setTextColor(pdf, []int{30, 41, 59})
		pdf.SetXY(x+22, y+2)
		pdf.CellFormat(colW-25, 5, limitText(item.value, 40), "", 0, "L", false, 0, "")
	}
	pdf.Ln(18)
}

func drawExecutiveSummary(pdf *gofpdf.Fpdf, font string, colors reportColors, result *model.AnalysisResult) {
	reportSectionTitle(pdf, font, colors, "一、核心结论")
	drawScoreBand(pdf, font, colors, result.MatchReport.Score)
	reportParagraph(pdf, font, colors, result.MatchReport.Summary)
	pdf.Ln(2)

	drawTwoColumnLists(pdf, font, colors, "优势", result.MatchReport.Strengths, "风险", result.MatchReport.Weaknesses)
}

func drawScoreBand(pdf *gofpdf.Fpdf, font string, colors reportColors, score float64) {
	ensureReportSpace(pdf, 20)
	x := pdf.GetX()
	y := pdf.GetY()
	w := 178.0
	setFillColor(pdf, colors.primaryBg)
	setDrawColor(pdf, colors.border)
	pdf.Rect(x, y, w, 16, "DF")
	setTextColor(pdf, colors.primary)
	pdf.SetFont(font, "B", 18)
	pdf.SetXY(x+4, y+3)
	pdf.Cell(22, 7, fmt.Sprintf("%.0f", score))
	pdf.SetFont(font, "", 9)
	setTextColor(pdf, []int{30, 41, 59})
	pdf.SetXY(x+27, y+3)
	pdf.Cell(40, 6, "综合匹配分")
	pdf.SetXY(x+27, y+9)
	setTextColor(pdf, colors.grayText)
	pdf.Cell(90, 5, scoreHint(score))
	drawScoreBar(pdf, colors, x+118, y+6, 66, 4.5, score)
	pdf.SetY(y + 20)
}

func drawScoreBar(pdf *gofpdf.Fpdf, colors reportColors, x, y, w, h, score float64) {
	setFillColor(pdf, []int{226, 232, 240})
	pdf.Rect(x, y, w, h, "F")
	fill := colors.red
	if score >= 75 {
		fill = colors.green
	} else if score >= 55 {
		fill = colors.amber
	}
	setFillColor(pdf, fill)
	pdf.Rect(x, y, w*clamp(score, 0, 100)/100, h, "F")
}

func drawTwoColumnLists(pdf *gofpdf.Fpdf, font string, colors reportColors, leftTitle string, leftItems []string, rightTitle string, rightItems []string) {
	ensureReportSpace(pdf, 46)
	startY := pdf.GetY()
	leftX := 16.0
	rightX := 108.0
	cardW := 86.0

	pdf.SetXY(leftX, startY)
	drawListCard(pdf, font, colors, leftTitle, leftItems, colors.green, colors.greenBg, cardW)
	leftEndY := pdf.GetY()

	pdf.SetXY(rightX, startY)
	drawListCard(pdf, font, colors, rightTitle, rightItems, colors.red, colors.redBg, cardW)
	rightEndY := pdf.GetY()

	if rightEndY > leftEndY {
		pdf.SetY(rightEndY + 2)
	} else {
		pdf.SetY(leftEndY + 2)
	}
}

func drawListCard(pdf *gofpdf.Fpdf, font string, colors reportColors, title string, items []string, tone []int, bg []int, width float64) {
	x := pdf.GetX()
	y := pdf.GetY()
	setFillColor(pdf, bg)
	setDrawColor(pdf, colors.border)
	pdf.Rect(x, y, width, 10, "DF")
	pdf.SetXY(x+3, y+2)
	pdf.SetFont(font, "B", 10)
	setTextColor(pdf, tone)
	pdf.Cell(width-6, 5, title)
	pdf.SetY(y + 13)
	pdf.SetX(x)
	reportBulletList(pdf, font, colors, items, width, tone)
}

func drawKeywordSection(pdf *gofpdf.Fpdf, font string, colors reportColors, analysis model.KeywordAnalysis) {
	reportSectionTitle(pdf, font, colors, "二、关键词缺口")
	drawChipGroup(pdf, font, colors, "岗位关键词", analysis.JobKeywords, colors.primary, colors.primaryBg)
	drawChipGroup(pdf, font, colors, "已覆盖关键词", analysis.MatchedKeywords, colors.green, colors.greenBg)
	drawChipGroup(pdf, font, colors, "缺失关键词", analysis.MissingKeywords, colors.red, colors.redBg)
}

func drawSuggestionSections(pdf *gofpdf.Fpdf, font string, colors reportColors, items []model.SectionSuggestion) {
	if len(items) == 0 {
		return
	}
	reportSectionTitle(pdf, font, colors, "三、分模块优化建议")
	for _, item := range items {
		ensureReportSpace(pdf, 34)
		drawSuggestionHeader(pdf, font, colors, emptyAs(item.Section, "未命名模块"))
		reportNamedList(pdf, font, colors, "问题", item.Problems, colors.red)
		reportNamedList(pdf, font, colors, "建议", item.Suggestions, colors.primary)
		if strings.TrimSpace(item.Before) != "" {
			reportTextBlock(pdf, font, colors, "修改前", limitText(item.Before, 420), colors.grayText, colors.grayBg)
		}
		if strings.TrimSpace(item.After) != "" {
			rewritten, factNotes := splitFactNotes(item.After)
			if strings.TrimSpace(rewritten) != "" {
				reportTextBlock(pdf, font, colors, "建议改写", limitText(rewritten, 620), colors.green, colors.greenBg)
			}
			if len(factNotes) > 0 {
				reportTextBlock(pdf, font, colors, "待补充事实", limitText(strings.Join(factNotes, "\n"), 420), colors.amber, colors.amberBg)
			}
		}
		pdf.Ln(3)
	}
}

func drawSuggestionHeader(pdf *gofpdf.Fpdf, font string, colors reportColors, title string) {
	x := pdf.GetX()
	y := pdf.GetY()
	setFillColor(pdf, colors.primaryBg)
	setDrawColor(pdf, colors.border)
	pdf.Rect(x, y, 178, 9, "DF")
	pdf.SetXY(x+3, y+2)
	pdf.SetFont(font, "B", 10)
	setTextColor(pdf, colors.primary)
	pdf.Cell(0, 5, title)
	pdf.SetY(y + 12)
}

func drawMarkdownAppendix(pdf *gofpdf.Fpdf, font string, colors reportColors, markdown string) {
	markdown = strings.TrimSpace(markdown)
	if markdown == "" {
		return
	}
	pdf.AddPage()
	reportSectionTitle(pdf, font, colors, "四、优化后简历 Markdown")
	reportParagraph(pdf, font, colors, "以下内容为本次分析生成的优化版简历草稿。未由用户提供证据的信息应作为建议补充项处理，不应直接写成既成事实。")
	reportTextBlock(pdf, font, colors, "草稿内容", limitText(markdown, 3600), colors.grayText, colors.grayBg)
}

func reportSectionTitle(pdf *gofpdf.Fpdf, font string, colors reportColors, title string) {
	ensureReportSpace(pdf, 18)
	pdf.Ln(1)
	x := pdf.GetX()
	y := pdf.GetY()
	setFillColor(pdf, colors.primary)
	pdf.Rect(x, y+1.5, 2.2, 7, "F")
	pdf.SetXY(x+5, y)
	pdf.SetFont(font, "B", 14)
	setTextColor(pdf, colors.primary)
	pdf.Cell(0, 8, title)
	pdf.Ln(11)
}

func reportParagraph(pdf *gofpdf.Fpdf, font string, colors reportColors, text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	ensureReportSpace(pdf, 16)
	pdf.SetFont(font, "", 9.4)
	pdf.SetTextColor(30, 41, 59)
	pdf.MultiCell(0, 5.6, text, "", "L", false)
	pdf.Ln(1)
}

func reportNamedList(pdf *gofpdf.Fpdf, font string, colors reportColors, title string, items []string, tone []int) {
	items = nonEmpty(items)
	if len(items) == 0 {
		return
	}
	ensureReportSpace(pdf, 12)
	pdf.SetFont(font, "B", 9.8)
	setTextColor(pdf, tone)
	pdf.Cell(0, 5.5, title)
	pdf.Ln(6)
	reportBulletList(pdf, font, colors, items, 178, tone)
}

func reportBulletList(pdf *gofpdf.Fpdf, font string, colors reportColors, items []string, width float64, tone []int) {
	x := pdf.GetX()
	for _, item := range nonEmpty(items) {
		ensureReportSpace(pdf, 9)
		y := pdf.GetY()
		setTextColor(pdf, tone)
		pdf.SetFont(font, "B", 9)
		pdf.SetXY(x, y)
		pdf.Cell(4, 5.2, "-")
		pdf.SetXY(x+5, y)
		pdf.SetFont(font, "", 8.9)
		pdf.SetTextColor(30, 41, 59)
		pdf.MultiCell(width-5, 5.2, strings.TrimSpace(item), "", "L", false)
		pdf.SetX(x)
	}
	pdf.Ln(1)
}

func drawChipGroup(pdf *gofpdf.Fpdf, font string, colors reportColors, title string, items []string, tone []int, bg []int) {
	items = nonEmpty(items)
	ensureReportSpace(pdf, 17)
	pdf.SetFont(font, "B", 9.8)
	setTextColor(pdf, tone)
	pdf.Cell(0, 5.5, title)
	pdf.Ln(7)
	if len(items) == 0 {
		reportParagraph(pdf, font, colors, "-")
		return
	}

	x0 := pdf.GetX()
	x := x0
	y := pdf.GetY()
	maxX := 194.0
	pdf.SetFont(font, "", 8.5)
	for _, item := range items {
		label := strings.TrimSpace(item)
		if label == "" {
			continue
		}
		w := pdf.GetStringWidth(label) + 8
		if w > 76 {
			w = 76
		}
		if x+w > maxX {
			x = x0
			y += 8
		}
		if y > 270 {
			pdf.AddPage()
			x = x0
			y = pdf.GetY()
		}
		setFillColor(pdf, bg)
		setDrawColor(pdf, colors.border)
		pdf.Rect(x, y, w, 6.3, "DF")
		setTextColor(pdf, tone)
		pdf.SetXY(x+3, y+1.2)
		pdf.CellFormat(w-6, 4, label, "", 0, "C", false, 0, "")
		x += w + 3
	}
	pdf.SetY(y + 10)
}

func reportTextBlock(pdf *gofpdf.Fpdf, font string, colors reportColors, label string, text string, tone []int, bg []int) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	ensureReportSpace(pdf, 20)
	pdf.SetFont(font, "B", 9.5)
	setTextColor(pdf, tone)
	pdf.Cell(0, 5.5, label)
	pdf.Ln(6)
	setFillColor(pdf, bg)
	setDrawColor(pdf, colors.border)
	pdf.SetFont(font, "", 8.8)
	pdf.SetTextColor(30, 41, 59)
	pdf.MultiCell(0, 5.2, text, "L", "L", true)
	pdf.Ln(2)
}

func splitFactNotes(text string) (string, []string) {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	body := make([]string, 0, len(lines))
	notes := make([]string, 0)
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.Contains(trimmed, "需补充") || strings.Contains(trimmed, "建议补充") || strings.Contains(trimmed, "待补充") {
			notes = append(notes, strings.Trim(trimmed, "[]"))
			continue
		}
		body = append(body, trimmed)
	}
	return strings.Join(body, "\n"), notes
}

func scoreHint(score float64) string {
	switch {
	case score >= 85:
		return "高度匹配，建议优先打磨表达与量化结果。"
	case score >= 70:
		return "匹配度较好，建议补齐关键词和证据链。"
	case score >= 50:
		return "具备部分基础，需要补强岗位核心能力证明。"
	default:
		return "差距较明显，建议先补齐关键经历和项目证据。"
	}
}

func reportStatusText(status model.AnalysisStatus) string {
	switch status {
	case model.StatusPending:
		return "待执行"
	case model.StatusRunning:
		return "运行中"
	case model.StatusCompleted:
		return "已完成"
	case model.StatusFailed:
		return "失败"
	default:
		return string(status)
	}
}

func reportRunTypeText(runType model.AgentRunType) string {
	switch runType {
	case model.RunTypeAnalysis:
		return "简历分析"
	default:
		return string(runType)
	}
}

func ensureReportSpace(pdf *gofpdf.Fpdf, needed float64) {
	if pdf.GetY()+needed > 278 {
		pdf.AddPage()
	}
}

func setTextColor(pdf *gofpdf.Fpdf, color []int) {
	pdf.SetTextColor(color[0], color[1], color[2])
}

func setFillColor(pdf *gofpdf.Fpdf, color []int) {
	pdf.SetFillColor(color[0], color[1], color[2])
}

func setDrawColor(pdf *gofpdf.Fpdf, color []int) {
	pdf.SetDrawColor(color[0], color[1], color[2])
}

func clamp(value, min, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func joinOrDash(items []string) string {
	values := nonEmpty(items)
	if len(values) == 0 {
		return "-"
	}
	return strings.Join(values, "、")
}

func emptyAs(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func limitText(value string, limit int) string {
	value = strings.TrimSpace(value)
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit]) + "..."
}
