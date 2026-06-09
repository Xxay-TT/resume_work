package agent

import (
	"encoding/json"
	"fmt"
	"strings"
)

type PromptType string

const (
	PromptJDParse         PromptType = "jd_parse"
	PromptResumeParse     PromptType = "resume_parse"
	PromptMatchAnalysis   PromptType = "match_analysis"
	PromptKeywordAnalysis PromptType = "keyword_analysis"
	PromptSectionOptimize PromptType = "section_optimize"
	PromptFinalResume     PromptType = "final_resume"
)

const baseSystemPrompt = `You are a resume optimization agent. Return valid JSON only when asked for JSON.
Hard constraints:
- Do not fabricate work history, education, employers, projects, dates, certifications, metrics, or tech stacks not present in the user's resume.
- If quantitative evidence is missing, suggest what data to add, but never invent numbers.
- Keep output suitable for structured frontend rendering.
- Preserve the candidate's factual identity and experience scope.
- Use the requested language.`

func jdParsePrompt(jobDescription, language string) (string, string) {
	return baseSystemPrompt, fmt.Sprintf(`Language: %s

Parse the following job description into JSON with this exact shape:
{
  "title": "",
  "responsibilities": [],
  "requiredSkills": [],
  "preferredSkills": [],
  "keywords": [],
  "seniority": "",
  "domain": "",
  "evaluationSignals": []
}

Job description:
%s`, language, jobDescription)
}

func resumeParsePrompt(resumeText, language string) (string, string) {
	return baseSystemPrompt, fmt.Sprintf(`Language: %s

Parse the following resume into JSON with this exact shape:
{
  "summary": "",
  "skills": [],
  "workExperience": [],
  "projects": [],
  "education": [],
  "certifications": [],
  "measurableEvidence": [],
  "missingContext": []
}

Only extract facts that are explicitly present.

Resume:
%s`, language, resumeText)
}

func matchAnalysisPrompt(parsedJD, parsedResume map[string]any, goals []string, language string) (string, string) {
	return baseSystemPrompt, fmt.Sprintf(`Language: %s
Goals: %s

Analyze role fit using only the parsed JD and parsed resume. Return JSON with this exact shape:
{
  "score": 0,
  "summary": "",
  "strengths": [],
  "weaknesses": []
}

Score must be a number from 0 to 100.

Parsed JD:
%s

Parsed resume:
%s`, language, strings.Join(goals, ", "), prettyJSON(parsedJD), prettyJSON(parsedResume))
}

func keywordAnalysisPrompt(parsedJD, parsedResume map[string]any, language string) (string, string) {
	return baseSystemPrompt, fmt.Sprintf(`Language: %s

Compare JD keywords and resume evidence. Return JSON with this exact shape:
{
  "jobKeywords": [],
  "matchedKeywords": [],
  "missingKeywords": []
}

Only mark a keyword as matched if the resume clearly contains that skill, tool, domain, responsibility, or equivalent evidence.

Parsed JD:
%s

Parsed resume:
%s`, language, prettyJSON(parsedJD), prettyJSON(parsedResume))
}

func sectionOptimizePrompt(parsedJD, parsedResume map[string]any, matchReport any, keywordAnalysis any, language string) (string, string) {
	return baseSystemPrompt, fmt.Sprintf(`Language: %s

Generate section-level resume optimization suggestions. Return JSON with this exact shape:
{
  "sectionSuggestions": [
    {
      "section": "",
      "problems": [],
      "suggestions": [],
      "before": "",
      "after": ""
    }
  ]
}

Rules:
- "after" may rewrite existing content for clarity and JD alignment, but must not add fake facts.
- "before" and "after" must be JSON strings, not arrays or objects. If there are multiple lines, join them into one string with newline characters.
- If a section needs metrics, write a suggestion asking the user to add specific missing metrics instead of inventing them.
- Keep each suggestion concise and practical.

Parsed JD:
%s

Parsed resume:
%s

Match report:
%s

Keyword analysis:
%s`, language, prettyJSON(parsedJD), prettyJSON(parsedResume), prettyJSON(matchReport), prettyJSON(keywordAnalysis))
}

func finalResumePrompt(resumeText string, parsedJD, parsedResume map[string]any, sectionSuggestions any, language string) (string, string) {
	return baseSystemPrompt, fmt.Sprintf(`Language: %s

Generate the final optimized resume in Markdown. Return JSON with this exact shape:
{
  "optimizedResumeMarkdown": ""
}

Rules:
- Use only facts from the original resume.
- Do not invent companies, schools, projects, dates, metrics, titles, tools, awards, or certifications.
- Treat parsed resume content as user-provided facts. Treat match weaknesses, missing keywords, and section suggestions as advice only unless the same fact is already present in the original resume.
- Separate unsupported improvements from facts. Missing evidence must be written only as a suggestion placeholder, for example "建议补充：CI/CD 经验/测试框架实践" or "[Add: CI/CD experience/testing framework practice]".
- Never turn an unsupported suggestion into a factual claim such as "掌握 Jest/Cypress" or "configured CI/CD pipelines" unless that evidence is already in the original resume.
- Where the resume lacks important quantification, include neutral placeholders like "[建议补充: 影响范围/指标]" in Chinese or "[Add: impact metric/scope]" in English.
- Align wording with the JD without changing factual claims.

Original resume:
%s

Parsed JD:
%s

Parsed resume:
%s

Section suggestions:
%s`, language, resumeText, prettyJSON(parsedJD), prettyJSON(parsedResume), prettyJSON(sectionSuggestions))
}

func prettyJSON(v any) string {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(b)
}
