import type {
  BasicInfo,
  CertificateItem,
  EducationItem,
  ProjectExperience,
  ResumeContent,
  SkillGroup,
  WorkExperience,
} from '@/types/resume';

function compact(values: Array<string | undefined>): string[] {
  return values.map((item) => item?.trim()).filter((item): item is string => Boolean(item));
}

function dateRange(startDate?: string, endDate?: string): string {
  return compact([startDate, endDate || '至今']).join(' - ');
}

function renderBullets(bullets?: string[]): string {
  return (bullets || [])
    .map((item) => item.trim())
    .filter(Boolean)
    .map((item) => `- ${item}`)
    .join('\n');
}

function renderBasic(basic: BasicInfo): string {
  const contacts = compact([
    basic.email,
    basic.phone,
    basic.location,
    basic.website,
    basic.github,
    basic.linkedin,
  ]);
  return [`# ${basic.name || '未命名简历'}`, contacts.join(' | ')].filter(Boolean).join('\n');
}

function renderSkills(skills: SkillGroup[]): string {
  if (!skills.length) return '';
  return [
    '## 技能',
    ...skills
      .filter((group) => group.category.trim() || group.items.some((item) => item.trim()))
      .map((group) => `- ${group.category || '技能'}：${group.items.filter(Boolean).join('、')}`),
  ].join('\n');
}

function renderExperiences(experiences: WorkExperience[]): string {
  if (!experiences.length) return '';
  return [
    '## 工作经历',
    ...experiences.map((item) =>
      compact([
        `### ${item.title || '职位'} | ${item.company || '公司'}`,
        compact([dateRange(item.startDate, item.endDate), item.location]).join(' | '),
        renderBullets(item.bullets),
      ]).join('\n'),
    ),
  ].join('\n\n');
}

function renderProjects(projects: ProjectExperience[]): string {
  if (!projects.length) return '';
  return [
    '## 项目经历',
    ...projects.map((item) =>
      compact([
        `### ${item.name || '项目'}${item.role ? ` | ${item.role}` : ''}`,
        compact([dateRange(item.startDate, item.endDate), item.techStack.filter(Boolean).join('、')]).join(' | '),
        renderBullets(item.bullets),
      ]).join('\n'),
    ),
  ].join('\n\n');
}

function renderEducation(education: EducationItem[]): string {
  if (!education.length) return '';
  return [
    '## 教育背景',
    ...education.map((item) =>
      compact([
        `### ${item.school || '学校'}${item.degree ? ` | ${item.degree}` : ''}${item.major ? ` | ${item.major}` : ''}`,
        dateRange(item.startDate, item.endDate),
        renderBullets(item.bullets),
      ]).join('\n'),
    ),
  ].join('\n\n');
}

function renderCertificates(certificates?: CertificateItem[]): string {
  if (!certificates?.length) return '';
  return [
    '## 证书 / 奖项',
    ...certificates
      .filter((item) => item.name.trim())
      .map((item) => `- ${compact([item.name, item.issuer, item.date]).join(' | ')}`),
  ].join('\n');
}

export function resumeContentToMarkdown(content: ResumeContent): string {
  return compact([
    renderBasic(content.basic),
    content.summary ? `## 个人总结\n${content.summary.trim()}` : '',
    renderSkills(content.skills),
    renderExperiences(content.experiences),
    renderProjects(content.projects),
    renderEducation(content.education),
    renderCertificates(content.certificates),
  ]).join('\n\n');
}

export function cloneResumeContent(content: ResumeContent): ResumeContent {
  return JSON.parse(JSON.stringify(content)) as ResumeContent;
}

export function renderModuleText(content: ResumeContent, key: keyof ResumeContent): string {
  if (key === 'basic') return renderBasic(content.basic);
  if (key === 'summary') return content.summary;
  if (key === 'skills') return renderSkills(content.skills);
  if (key === 'experiences') return renderExperiences(content.experiences);
  if (key === 'projects') return renderProjects(content.projects);
  if (key === 'education') return renderEducation(content.education);
  return renderCertificates(content.certificates);
}
