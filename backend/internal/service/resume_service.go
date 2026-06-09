package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"resume-agent/backend/internal/model"
	"resume-agent/backend/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type ResumeService struct {
	resumeRepo   *repository.ResumeRepository
	analysisRepo *repository.AnalysisRepository
}

func NewResumeService(resumeRepo *repository.ResumeRepository, analysisRepo *repository.AnalysisRepository) *ResumeService {
	return &ResumeService{resumeRepo: resumeRepo, analysisRepo: analysisRepo}
}

type CreateResumeRequest struct {
	UserID       string               `json:"userId"`
	Title        string               `json:"title"`
	SourceType   string               `json:"sourceType"`
	OriginalText string               `json:"originalText"`
	ContentJSON  *model.ResumeContent `json:"contentJson"`
	VersionName  string               `json:"versionName"`
}

type CreateVersionRequest struct {
	VersionName      string              `json:"versionName"`
	TargetRole       string              `json:"targetRole"`
	TargetCompany    string              `json:"targetCompany"`
	JobDescriptionID string              `json:"jobDescriptionId"`
	AnalysisTaskID   string              `json:"analysisTaskId"`
	MatchScore       float64             `json:"matchScore"`
	ContentJSON      model.ResumeContent `json:"contentJson" binding:"required"`
	ContentMarkdown  string              `json:"contentMarkdown"`
}

type UpdateVersionRequest struct {
	VersionName     string              `json:"versionName"`
	TargetRole      string              `json:"targetRole"`
	TargetCompany   string              `json:"targetCompany"`
	MatchScore      float64             `json:"matchScore"`
	ContentJSON     model.ResumeContent `json:"contentJson" binding:"required"`
	ContentMarkdown string              `json:"contentMarkdown"`
}

type DuplicateVersionRequest struct {
	VersionName string `json:"versionName"`
}

type AdoptAnalysisRequest struct {
	ResumeTitle   string `json:"resumeTitle"`
	VersionName   string `json:"versionName"`
	TargetRole    string `json:"targetRole"`
	TargetCompany string `json:"targetCompany"`
	UserID        string `json:"userId"`
}

type AdoptAnalysisResponse struct {
	ResumeID         string `json:"resumeId"`
	VersionID        string `json:"versionId"`
	JobDescriptionID string `json:"jobDescriptionId"`
}

type RenderMarkdownResponse struct {
	ContentMarkdown string `json:"contentMarkdown"`
}

func (s *ResumeService) CreateResume(ctx context.Context, req CreateResumeRequest) (*model.ResumeDocument, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "未命名简历"
	}
	sourceType := strings.TrimSpace(req.SourceType)
	if sourceType == "" {
		sourceType = "text"
	}

	resume := &model.ResumeDocument{
		ID:           uuid.NewString(),
		UserID:       req.UserID,
		Title:        title,
		SourceType:   sourceType,
		OriginalText: req.OriginalText,
	}
	if err := s.resumeRepo.CreateResume(ctx, resume); err != nil {
		return nil, err
	}

	if req.ContentJSON != nil {
		version := &model.ResumeVersion{
			ID:              uuid.NewString(),
			ResumeID:        resume.ID,
			VersionName:     defaultVersionName(req.VersionName),
			ContentJSON:     *req.ContentJSON,
			ContentMarkdown: RenderResumeMarkdown(*req.ContentJSON),
		}
		if err := s.resumeRepo.CreateVersion(ctx, version); err != nil {
			return nil, err
		}
		if err := s.resumeRepo.SetCurrentVersion(ctx, resume.ID, version.ID); err != nil {
			return nil, err
		}
		resume.CurrentVersionID = version.ID
		resume.CurrentVersion = version
	}

	return resume, nil
}

func (s *ResumeService) GetResume(ctx context.Context, id string) (*model.ResumeDocument, error) {
	return s.resumeRepo.GetResume(ctx, id)
}

func (s *ResumeService) ListVersions(ctx context.Context, resumeID string) ([]model.ResumeVersion, error) {
	resume, err := s.resumeRepo.GetResume(ctx, resumeID)
	if err != nil {
		return nil, err
	}
	if resume == nil {
		return nil, pgx.ErrNoRows
	}
	return s.resumeRepo.ListVersions(ctx, resumeID)
}

func (s *ResumeService) CreateVersion(ctx context.Context, resumeID string, req CreateVersionRequest) (*model.ResumeVersion, error) {
	resume, err := s.resumeRepo.GetResume(ctx, resumeID)
	if err != nil {
		return nil, err
	}
	if resume == nil {
		return nil, pgx.ErrNoRows
	}
	markdown := strings.TrimSpace(req.ContentMarkdown)
	if markdown == "" {
		markdown = RenderResumeMarkdown(req.ContentJSON)
	}
	version := &model.ResumeVersion{
		ID:               uuid.NewString(),
		ResumeID:         resumeID,
		VersionName:      defaultVersionName(req.VersionName),
		TargetRole:       req.TargetRole,
		TargetCompany:    req.TargetCompany,
		JobDescriptionID: req.JobDescriptionID,
		AnalysisTaskID:   req.AnalysisTaskID,
		MatchScore:       req.MatchScore,
		ContentJSON:      req.ContentJSON,
		ContentMarkdown:  markdown,
	}
	if err := s.resumeRepo.CreateVersion(ctx, version); err != nil {
		return nil, err
	}
	return version, nil
}

func (s *ResumeService) GetVersion(ctx context.Context, versionID string) (*model.ResumeVersion, error) {
	return s.resumeRepo.GetVersion(ctx, versionID)
}

func (s *ResumeService) UpdateVersion(ctx context.Context, versionID string, req UpdateVersionRequest) (*model.ResumeVersion, error) {
	markdown := strings.TrimSpace(req.ContentMarkdown)
	if markdown == "" {
		markdown = RenderResumeMarkdown(req.ContentJSON)
	}
	version := &model.ResumeVersion{
		ID:              versionID,
		VersionName:     defaultVersionName(req.VersionName),
		TargetRole:      req.TargetRole,
		TargetCompany:   req.TargetCompany,
		MatchScore:      req.MatchScore,
		ContentJSON:     req.ContentJSON,
		ContentMarkdown: markdown,
	}
	if err := s.resumeRepo.UpdateVersion(ctx, version); err != nil {
		return nil, err
	}
	return version, nil
}

func (s *ResumeService) DuplicateVersion(ctx context.Context, versionID string, req DuplicateVersionRequest) (*model.ResumeVersion, error) {
	source, err := s.resumeRepo.GetVersion(ctx, versionID)
	if err != nil {
		return nil, err
	}
	if source == nil {
		return nil, pgx.ErrNoRows
	}
	duplicate := &model.ResumeVersion{
		ID:          uuid.NewString(),
		ResumeID:    source.ResumeID,
		VersionName: defaultVersionName(req.VersionName),
		ContentJSON: source.ContentJSON,
	}
	if strings.TrimSpace(req.VersionName) == "" {
		duplicate.VersionName = source.VersionName + " 副本"
	}
	if err := s.resumeRepo.DuplicateVersion(ctx, source, duplicate); err != nil {
		return nil, err
	}
	return s.resumeRepo.GetVersion(ctx, duplicate.ID)
}

func (s *ResumeService) SetCurrentVersion(ctx context.Context, versionID string) (*model.ResumeDocument, error) {
	version, err := s.resumeRepo.GetVersion(ctx, versionID)
	if err != nil {
		return nil, err
	}
	if version == nil {
		return nil, pgx.ErrNoRows
	}
	if err := s.resumeRepo.SetCurrentVersion(ctx, version.ResumeID, versionID); err != nil {
		return nil, err
	}
	return s.resumeRepo.GetResume(ctx, version.ResumeID)
}

func (s *ResumeService) AdoptAnalysis(ctx context.Context, taskID string, req AdoptAnalysisRequest) (*AdoptAnalysisResponse, error) {
	task, err := s.analysisRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, pgx.ErrNoRows
	}
	if task.Status != model.StatusCompleted || task.Result == nil {
		return nil, fmt.Errorf("analysis task is not completed")
	}

	targetRole := strings.TrimSpace(req.TargetRole)
	if targetRole == "" {
		targetRole = stringValue(task.Result.ParsedJD, "title")
	}

	resume := &model.ResumeDocument{
		ID:           uuid.NewString(),
		UserID:       req.UserID,
		Title:        defaultResumeTitle(req.ResumeTitle, targetRole),
		SourceType:   "optimized",
		OriginalText: task.ResumeText,
	}
	jd := &model.JobDescription{
		ID:         uuid.NewString(),
		Title:      targetRole,
		Company:    req.TargetCompany,
		RawText:    task.JobDescription,
		ParsedJSON: task.Result.ParsedJD,
	}
	content := BuildResumeContentFromAnalysis(task.Result)
	markdown := strings.TrimSpace(task.Result.OptimizedResumeMarkdown)
	if markdown == "" {
		markdown = RenderResumeMarkdown(content)
	}
	version := &model.ResumeVersion{
		ID:               uuid.NewString(),
		ResumeID:         resume.ID,
		VersionName:      defaultVersionName(req.VersionName),
		TargetRole:       targetRole,
		TargetCompany:    req.TargetCompany,
		JobDescriptionID: jd.ID,
		AnalysisTaskID:   task.ID,
		MatchScore:       task.Result.MatchReport.Score,
		ContentJSON:      content,
		ContentMarkdown:  markdown,
	}

	if err := s.resumeRepo.AdoptAnalysisResult(ctx, resume, jd, version); err != nil {
		return nil, err
	}
	if err := s.analysisRepo.AddGeneratedVersionID(ctx, task.ID, version.ID); err != nil {
		return nil, err
	}
	return &AdoptAnalysisResponse{ResumeID: resume.ID, VersionID: version.ID, JobDescriptionID: jd.ID}, nil
}

func RenderResumeMarkdown(content model.ResumeContent) string {
	var b strings.Builder

	name := strings.TrimSpace(content.Basic.Name)
	if name != "" {
		writeHeading(&b, 1, name)
		writeContactLine(&b, content.Basic)
	}

	if strings.TrimSpace(content.Summary) != "" {
		writeHeading(&b, 2, "个人总结")
		writeParagraph(&b, content.Summary)
	}

	if len(content.Skills) > 0 {
		writeHeading(&b, 2, "技能")
		for _, group := range content.Skills {
			if len(group.Items) == 0 {
				continue
			}
			category := strings.TrimSpace(group.Category)
			if category == "" {
				category = "技能"
			}
			writeLine(&b, "- **"+category+"**："+strings.Join(group.Items, "、"))
		}
		b.WriteString("\n")
	}

	if len(content.Experiences) > 0 {
		writeHeading(&b, 2, "工作经历")
		for _, item := range content.Experiences {
			title := strings.TrimSpace(strings.Join(nonEmpty([]string{item.Company, item.Title}), " | "))
			if title == "" {
				title = "工作经历"
			}
			writeHeading(&b, 3, title)
			writeMeta(&b, item.StartDate, item.EndDate, item.Location)
			writeBullets(&b, item.Bullets)
		}
	}

	if len(content.Projects) > 0 {
		writeHeading(&b, 2, "项目经历")
		for _, item := range content.Projects {
			title := strings.TrimSpace(item.Name)
			if title == "" {
				title = "项目"
			}
			writeHeading(&b, 3, title)
			writeMeta(&b, item.StartDate, item.EndDate, item.Role)
			if len(item.TechStack) > 0 {
				writeLine(&b, "**技术栈**："+strings.Join(item.TechStack, "、"))
			}
			writeBullets(&b, item.Bullets)
		}
	}

	if len(content.Education) > 0 {
		writeHeading(&b, 2, "教育背景")
		for _, item := range content.Education {
			title := strings.TrimSpace(strings.Join(nonEmpty([]string{item.School, item.Degree, item.Major}), " | "))
			if title == "" {
				title = "教育经历"
			}
			writeHeading(&b, 3, title)
			writeMeta(&b, item.StartDate, item.EndDate, "")
			writeBullets(&b, item.Bullets)
		}
	}

	if len(content.Certificates) > 0 {
		writeHeading(&b, 2, "证书与荣誉")
		for _, item := range content.Certificates {
			parts := nonEmpty([]string{item.Name, item.Issuer, item.Date})
			if len(parts) > 0 {
				writeLine(&b, "- "+strings.Join(parts, " | "))
			}
		}
		b.WriteString("\n")
	}

	return strings.TrimSpace(b.String())
}

func BuildResumeContentFromAnalysis(result *model.AnalysisResult) model.ResumeContent {
	if result == nil {
		return model.ResumeContent{}
	}
	parsed := result.ParsedResume
	content := model.ResumeContent{
		Summary:      stringValue(parsed, "summary"),
		Skills:       buildSkillGroups(parsed["skills"]),
		Experiences:  buildWorkExperiences(parsed["workExperience"]),
		Projects:     buildProjects(parsed["projects"]),
		Education:    buildEducation(parsed["education"]),
		Certificates: buildCertificates(parsed["certifications"]),
	}
	if strings.TrimSpace(content.Summary) == "" {
		content.Summary = firstMarkdownParagraph(result.OptimizedResumeMarkdown)
	}
	return content
}

func buildSkillGroups(value any) []model.SkillGroup {
	items := stringSlice(value)
	if len(items) == 0 {
		return nil
	}
	groups := make([]model.SkillGroup, 0, len(items))
	for _, item := range items {
		category, values := splitSkillLine(item)
		groups = append(groups, model.SkillGroup{Category: category, Items: values})
	}
	return groups
}

func buildWorkExperiences(value any) []model.WorkExperience {
	list := anySlice(value)
	items := make([]model.WorkExperience, 0, len(list))
	for _, raw := range list {
		m := anyMap(raw)
		if len(m) == 0 {
			continue
		}
		items = append(items, model.WorkExperience{
			ID:        uuid.NewString(),
			Company:   stringValue(m, "company"),
			Title:     stringValue(m, "title"),
			StartDate: firstNonEmpty(stringValue(m, "startDate"), stringValue(m, "dates")),
			EndDate:   stringValue(m, "endDate"),
			Location:  stringValue(m, "location"),
			Bullets:   firstStringSlice(m["bullets"], m["responsibilities"]),
		})
	}
	return items
}

func buildProjects(value any) []model.ProjectExperience {
	list := anySlice(value)
	items := make([]model.ProjectExperience, 0, len(list))
	for _, raw := range list {
		m := anyMap(raw)
		if len(m) == 0 {
			continue
		}
		start, end := splitDateRange(stringValue(m, "dates"))
		items = append(items, model.ProjectExperience{
			ID:        uuid.NewString(),
			Name:      stringValue(m, "name"),
			Role:      stringValue(m, "role"),
			StartDate: firstNonEmpty(stringValue(m, "startDate"), start),
			EndDate:   firstNonEmpty(stringValue(m, "endDate"), end),
			TechStack: splitTechStack(stringValue(m, "techStack")),
			Bullets:   firstStringSlice(m["bullets"], m["responsibilities"], m["description"]),
		})
	}
	return items
}

func buildEducation(value any) []model.EducationItem {
	list := anySlice(value)
	items := make([]model.EducationItem, 0, len(list))
	for _, raw := range list {
		m := anyMap(raw)
		if len(m) == 0 {
			continue
		}
		start, end := splitDateRange(stringValue(m, "dates"))
		items = append(items, model.EducationItem{
			ID:        uuid.NewString(),
			School:    stringValue(m, "school"),
			Degree:    stringValue(m, "degree"),
			Major:     stringValue(m, "major"),
			StartDate: firstNonEmpty(stringValue(m, "startDate"), start),
			EndDate:   firstNonEmpty(stringValue(m, "endDate"), end),
			Bullets:   firstStringSlice(m["bullets"]),
		})
	}
	return items
}

func buildCertificates(value any) []model.CertificateItem {
	items := stringSlice(value)
	certificates := make([]model.CertificateItem, 0, len(items))
	for _, item := range items {
		certificates = append(certificates, model.CertificateItem{
			ID:   uuid.NewString(),
			Name: item,
		})
	}
	return certificates
}

func defaultVersionName(name string) string {
	name = strings.TrimSpace(name)
	if name != "" {
		return name
	}
	return "版本 " + time.Now().Format("2006-01-02 15:04")
}

func defaultResumeTitle(title, targetRole string) string {
	title = strings.TrimSpace(title)
	if title != "" {
		return title
	}
	targetRole = strings.TrimSpace(targetRole)
	if targetRole != "" {
		return targetRole + " 优化简历"
	}
	return "优化简历"
}

func writeHeading(b *strings.Builder, level int, text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	b.WriteString(strings.Repeat("#", level))
	b.WriteString(" ")
	b.WriteString(text)
	b.WriteString("\n\n")
}

func writeParagraph(b *strings.Builder, text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	b.WriteString(text)
	b.WriteString("\n\n")
}

func writeLine(b *strings.Builder, text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	b.WriteString(text)
	b.WriteString("\n")
}

func writeBullets(b *strings.Builder, bullets []string) {
	for _, bullet := range bullets {
		if strings.TrimSpace(bullet) != "" {
			writeLine(b, "- "+strings.TrimSpace(bullet))
		}
	}
	b.WriteString("\n")
}

func writeMeta(b *strings.Builder, start, end, extra string) {
	parts := nonEmpty([]string{joinDate(start, end), extra})
	if len(parts) > 0 {
		writeLine(b, strings.Join(parts, " | "))
		b.WriteString("\n")
	}
}

func writeContactLine(b *strings.Builder, basic model.BasicInfo) {
	parts := nonEmpty([]string{basic.Email, basic.Phone, basic.Location, basic.Website, basic.GitHub, basic.LinkedIn})
	if len(parts) > 0 {
		b.WriteString(strings.Join(parts, " | "))
		b.WriteString("\n\n")
	}
}

func joinDate(start, end string) string {
	start = strings.TrimSpace(start)
	end = strings.TrimSpace(end)
	if start == "" && end == "" {
		return ""
	}
	if end == "" {
		end = "至今"
	}
	if start == "" {
		return end
	}
	return start + " - " + end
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

func stringValue(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	switch v := m[key].(type) {
	case string:
		return strings.TrimSpace(v)
	case fmt.Stringer:
		return strings.TrimSpace(v.String())
	default:
		if v == nil {
			return ""
		}
		return strings.TrimSpace(fmt.Sprint(v))
	}
}

func stringSlice(value any) []string {
	switch v := value.(type) {
	case []string:
		return v
	case []any:
		result := make([]string, 0, len(v))
		for _, item := range v {
			text := strings.TrimSpace(fmt.Sprint(item))
			if text != "" {
				result = append(result, text)
			}
		}
		return result
	case string:
		if strings.TrimSpace(v) == "" {
			return nil
		}
		return []string{strings.TrimSpace(v)}
	default:
		return nil
	}
}

func firstStringSlice(values ...any) []string {
	for _, value := range values {
		items := stringSlice(value)
		if len(items) > 0 {
			return items
		}
	}
	return nil
}

func anySlice(value any) []any {
	switch v := value.(type) {
	case []any:
		return v
	case []map[string]any:
		result := make([]any, 0, len(v))
		for _, item := range v {
			result = append(result, item)
		}
		return result
	default:
		return nil
	}
}

func anyMap(value any) map[string]any {
	switch v := value.(type) {
	case map[string]any:
		return v
	default:
		return nil
	}
}

func splitSkillLine(value string) (string, []string) {
	parts := strings.SplitN(value, "：", 2)
	if len(parts) == 1 {
		parts = strings.SplitN(value, ":", 2)
	}
	if len(parts) == 2 {
		return strings.TrimSpace(parts[0]), splitList(parts[1])
	}
	return "技能", []string{strings.TrimSpace(value)}
}

func splitTechStack(value string) []string {
	return splitList(value)
}

func splitList(value string) []string {
	re := regexp.MustCompile(`[、,，+/|]`)
	raw := re.Split(value, -1)
	result := make([]string, 0, len(raw))
	for _, item := range raw {
		item = strings.TrimSpace(item)
		if item != "" {
			result = append(result, item)
		}
	}
	return result
}

func splitDateRange(value string) (string, string) {
	if strings.TrimSpace(value) == "" {
		return "", ""
	}
	re := regexp.MustCompile(`\s*(?:~|至|-|—|–)\s*`)
	parts := re.Split(value, 2)
	if len(parts) == 2 {
		return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
	}
	return strings.TrimSpace(value), ""
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func firstMarkdownParagraph(markdown string) string {
	for _, line := range strings.Split(markdown, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "-") {
			continue
		}
		return line
	}
	return ""
}
