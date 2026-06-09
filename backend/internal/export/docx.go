package export

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"strings"

	"resume-agent/backend/internal/model"
)

func GenerateDOCX(version *model.ResumeVersion, tmpl *model.ResumeTemplate) ([]byte, error) {
	var document bytes.Buffer
	document.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`)
	content := version.ContentJSON

	if content.Basic.Name != "" {
		docxParagraph(&document, content.Basic.Name, true)
	}
	contact := strings.Join(nonEmpty([]string{content.Basic.Email, content.Basic.Phone, content.Basic.Location, content.Basic.Website, content.Basic.GitHub, content.Basic.LinkedIn}), " | ")
	docxParagraph(&document, contact, false)
	docxSection(&document, "个人总结")
	docxParagraph(&document, content.Summary, false)
	docxSection(&document, "技能")
	for _, group := range content.Skills {
		if len(group.Items) > 0 {
			docxParagraph(&document, group.Category+"："+strings.Join(group.Items, "、"), false)
		}
	}
	docxSection(&document, "工作经历")
	for _, item := range content.Experiences {
		docxParagraph(&document, strings.Join(nonEmpty([]string{item.Company, item.Title}), " | "), true)
		docxParagraph(&document, strings.Join(nonEmpty([]string{dateRange(item.StartDate, item.EndDate), item.Location}), " | "), false)
		for _, bullet := range item.Bullets {
			docxParagraph(&document, "• "+bullet, false)
		}
	}
	docxSection(&document, "项目经历")
	for _, item := range content.Projects {
		docxParagraph(&document, item.Name, true)
		docxParagraph(&document, strings.Join(nonEmpty([]string{dateRange(item.StartDate, item.EndDate), item.Role}), " | "), false)
		if len(item.TechStack) > 0 {
			docxParagraph(&document, "技术栈："+strings.Join(item.TechStack, "、"), false)
		}
		for _, bullet := range item.Bullets {
			docxParagraph(&document, "• "+bullet, false)
		}
	}
	docxSection(&document, "教育背景")
	for _, item := range content.Education {
		docxParagraph(&document, strings.Join(nonEmpty([]string{item.School, item.Degree, item.Major}), " | "), true)
		docxParagraph(&document, dateRange(item.StartDate, item.EndDate), false)
		for _, bullet := range item.Bullets {
			docxParagraph(&document, "• "+bullet, false)
		}
	}
	docxSection(&document, "证书与荣誉")
	for _, item := range content.Certificates {
		docxParagraph(&document, strings.Join(nonEmpty([]string{item.Name, item.Issuer, item.Date}), " | "), false)
	}
	document.WriteString(`<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1000" w:right="1000" w:bottom="1000" w:left="1000"/></w:sectPr></w:body></w:document>`)

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	files := map[string]string{
		"[Content_Types].xml":          contentTypesXML,
		"_rels/.rels":                  relsXML,
		"word/_rels/document.xml.rels": documentRelsXML,
		"word/document.xml":            document.String(),
		"word/styles.xml":              stylesXML,
	}
	for name, body := range files {
		f, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := f.Write([]byte(body)); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func docxSection(b *bytes.Buffer, text string) {
	if strings.TrimSpace(text) != "" {
		docxParagraph(b, text, true)
	}
}

func docxParagraph(b *bytes.Buffer, text string, bold bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	b.WriteString(`<w:p><w:r>`)
	if bold {
		b.WriteString(`<w:rPr><w:b/></w:rPr>`)
	}
	b.WriteString(`<w:t xml:space="preserve">`)
	xml.EscapeText(b, []byte(text))
	b.WriteString(`</w:t></w:r></w:p>`)
}

const contentTypesXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
<Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>
</Types>`

const relsXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`

const documentRelsXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"></Relationships>`

const stylesXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/></w:style>
</w:styles>`
