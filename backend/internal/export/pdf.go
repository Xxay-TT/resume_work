package export

import (
	"bytes"
	"os"
	"strings"

	"resume-agent/backend/internal/model"

	"github.com/jung-kurt/gofpdf"
)

func GeneratePDF(version *model.ResumeVersion, tmpl *model.ResumeTemplate) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	font := configureFont(pdf)
	pdf.SetMargins(16, 14, 16)
	pdf.SetAutoPageBreak(true, 14)
	pdf.AddPage()

	content := version.ContentJSON
	accent := []int{31, 41, 55}
	if tmpl.ID == "tech-modern" {
		accent = []int{37, 99, 235}
	} else if tmpl.ID == "business-clean" {
		accent = []int{4, 120, 87}
	}

	if content.Basic.Name != "" {
		pdf.SetFont(font, "B", 20)
		pdf.SetTextColor(accent[0], accent[1], accent[2])
		pdf.Cell(0, 10, content.Basic.Name)
		pdf.Ln(10)
	}
	contact := strings.Join(nonEmpty([]string{content.Basic.Email, content.Basic.Phone, content.Basic.Location, content.Basic.Website, content.Basic.GitHub, content.Basic.LinkedIn}), " | ")
	if contact != "" {
		pdf.SetFont(font, "", 9)
		pdf.SetTextColor(80, 80, 80)
		pdf.MultiCell(0, 5, contact, "", "L", false)
		pdf.Ln(2)
	}

	writePDFSection(pdf, font, accent, "个人总结")
	writePDFParagraph(pdf, font, content.Summary)

	if len(content.Skills) > 0 {
		writePDFSection(pdf, font, accent, "技能")
		for _, group := range content.Skills {
			if len(group.Items) > 0 {
				writePDFParagraph(pdf, font, group.Category+"："+strings.Join(group.Items, "、"))
			}
		}
	}
	if len(content.Experiences) > 0 {
		writePDFSection(pdf, font, accent, "工作经历")
		for _, item := range content.Experiences {
			writePDFTitle(pdf, font, strings.Join(nonEmpty([]string{item.Company, item.Title}), " | "))
			writePDFMeta(pdf, font, dateRange(item.StartDate, item.EndDate), item.Location)
			writePDFBullets(pdf, font, item.Bullets)
		}
	}
	if len(content.Projects) > 0 {
		writePDFSection(pdf, font, accent, "项目经历")
		for _, item := range content.Projects {
			writePDFTitle(pdf, font, item.Name)
			writePDFMeta(pdf, font, dateRange(item.StartDate, item.EndDate), item.Role)
			if len(item.TechStack) > 0 {
				writePDFParagraph(pdf, font, "技术栈："+strings.Join(item.TechStack, "、"))
			}
			writePDFBullets(pdf, font, item.Bullets)
		}
	}
	if len(content.Education) > 0 {
		writePDFSection(pdf, font, accent, "教育背景")
		for _, item := range content.Education {
			writePDFTitle(pdf, font, strings.Join(nonEmpty([]string{item.School, item.Degree, item.Major}), " | "))
			writePDFMeta(pdf, font, dateRange(item.StartDate, item.EndDate), "")
			writePDFBullets(pdf, font, item.Bullets)
		}
	}
	if len(content.Certificates) > 0 {
		writePDFSection(pdf, font, accent, "证书与荣誉")
		for _, item := range content.Certificates {
			writePDFParagraph(pdf, font, strings.Join(nonEmpty([]string{item.Name, item.Issuer, item.Date}), " | "))
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func configureFont(pdf *gofpdf.Fpdf) string {
	candidates := []string{
		`C:\Windows\Fonts\msyh.ttf`,
		`C:\Windows\Fonts\simhei.ttf`,
		`C:\Windows\Fonts\simsun.ttc`,
		"/usr/share/opentype/noto/NotoSansCJK-Regular.ttc",
		"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
		"/usr/share/fonts/opentype/noto/NotoSansCJK-Bold.ttc",
		"/usr/share/fonts/truetype/noto/NotoSansCJK-Regular.ttc",
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			pdf.AddUTF8Font("local", "", path)
			pdf.AddUTF8Font("local", "B", path)
			return "local"
		}
	}
	return "Arial"
}

func writePDFSection(pdf *gofpdf.Fpdf, font string, accent []int, title string) {
	if title == "" {
		return
	}
	pdf.Ln(2)
	pdf.SetFont(font, "B", 13)
	pdf.SetTextColor(accent[0], accent[1], accent[2])
	pdf.Cell(0, 8, title)
	pdf.Ln(8)
	pdf.SetDrawColor(210, 210, 210)
	pdf.Line(16, pdf.GetY(), 194, pdf.GetY())
	pdf.Ln(2)
}

func writePDFTitle(pdf *gofpdf.Fpdf, font, text string) {
	if text == "" {
		return
	}
	pdf.SetFont(font, "B", 10.5)
	pdf.SetTextColor(20, 20, 20)
	pdf.MultiCell(0, 5.5, text, "", "L", false)
}

func writePDFMeta(pdf *gofpdf.Fpdf, font, left, right string) {
	text := strings.Join(nonEmpty([]string{left, right}), " | ")
	if text == "" {
		return
	}
	pdf.SetFont(font, "", 8.5)
	pdf.SetTextColor(90, 90, 90)
	pdf.MultiCell(0, 4.5, text, "", "L", false)
}

func writePDFParagraph(pdf *gofpdf.Fpdf, font, text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	pdf.SetFont(font, "", 9.5)
	pdf.SetTextColor(30, 30, 30)
	pdf.MultiCell(0, 5.2, text, "", "L", false)
	pdf.Ln(1)
}

func writePDFBullets(pdf *gofpdf.Fpdf, font string, items []string) {
	for _, item := range items {
		if strings.TrimSpace(item) != "" {
			writePDFParagraph(pdf, font, "• "+strings.TrimSpace(item))
		}
	}
}
