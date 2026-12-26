-- Copyright 2026 FlairCV Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- Basic prompt stubs for self-hosted deployments.
-- These produce functional but lower-quality results compared to the
-- proprietary platform templates. Self-hosters should replace these
-- with their own engineered prompts.

INSERT INTO ai_prompt_templates (owner_type, owner_id, pipeline_step, name, description, prompt_body, model_hint, version, is_active) VALUES

-- parse_job: Extract structured data from raw job description text
('platform', NULL, 'parse_job', 'Job Description Parser (Stub)', 'Extracts job title, requirements, skills, and responsibilities from raw job description text.',
'You are a job description parser. Extract the following from the job description below:
1. Job title
2. Requirements (list)
3. Required skills (list)
4. Responsibilities (list)
5. Company name
6. Location
7. Salary range (if mentioned)

Return as JSON with keys: job_title, requirements, skills, responsibilities, company_name, location, salary_range.

Job Description:
{{job_description_raw}}',
NULL, 1, true),

-- research_company: Basic company info extraction
('platform', NULL, 'research_company', 'Company Research (Stub)', 'Extracts basic company information from the job description context.',
'Based on the following company name and job description, provide a brief research summary:

Company: {{company_name}}
Job Description: {{job_description}}

Return as JSON with keys: industry, company_size_estimate, culture_notes, key_values.
Keep responses concise and factual. If information is not available, set the value to null.',
NULL, 1, true),

-- select_accomplishments: Match accomplishments and experience details to job requirements
('platform', NULL, 'select_accomplishments', 'Accomplishment & Detail Selector (Stub)', 'Selects the most relevant accomplishments and experience details from the user database based on job requirements.',
'You are selecting the most relevant accomplishments and experience details for a job application.

Job Requirements:
{{job_requirements}}

Required Skills:
{{job_skills}}

Available Accomplishments:
{{accomplishments_json}}

Available Skills:
{{skills_json}}

Work Experiences with Detail Lines:
{{work_experiences_json}}

Instructions:
1. Select the 8-12 most relevant accomplishments. Rank by relevance to the job.
2. For each work experience, select the most relevant detail lines (raw descriptions of what the person did). These will be rewritten into polished CV bullets in the next step.
3. Identify skills to emphasize based on both the skills table and skills evident from the experience details.

Return as JSON with keys:
- selected_accomplishment_ids (array of UUIDs)
- selected_details (object mapping experience_id to array of detail_id strings — only include experiences that have relevant details)
- skill_emphasis (array of skill names to highlight)
- suggested_summary (2-3 sentence professional summary tailored to this role)',
NULL, 1, true),

-- cover_letter: Generate a tailored cover letter
('platform', NULL, 'cover_letter', 'Cover Letter Generator (Stub)', 'Generates a tailored cover letter based on job context and selected accomplishments.',
'Write a professional cover letter for the following application.

Date: {{todays_date}}

Job: {{job_title}} at {{company_name}}

Job Description:
{{job_description}}

Company Research:
{{company_research_json}}

Key Accomplishments:
{{selected_accomplishments_json}}

FORMATTING RULES:
- Start with a sender header block using these exact markers (one per line): {{SENDER_NAME}}, {{SENDER_ADDRESS}}, {{SENDER_EMAIL}}, {{SENDER_PHONE}}, {{SENDER_LINKEDIN}}.
- Include the date provided above below the sender block, written in the conventional date format of the letter''s language.
- Use the standard professional greeting of the letter''s language addressed to the hiring team (the equivalent of "Dear Hiring Team,"). The greeting, date, and sign-off must be in the same language as the rest of the letter.
- Write 3-4 concise, professional paragraphs. Reference specific accomplishments that align with the role. Mention the company by name and demonstrate knowledge of their work.
- Sign off with {{SENDER_NAME}}.
- Do NOT use bracket placeholders like [Your Name] or [Hiring Manager]. Only use the {{SENDER_*}} markers listed above for personal details.',
NULL, 1, true),

-- suggest_accomplishments: Suggest common accomplishments for a role
('platform', NULL, 'suggest_accomplishments', 'Accomplishment Suggestions (Stub)', 'Suggests common accomplishments for a given job title.',
 '<banned_vocabulary>
  <verbs_and_phrases>
    spearheaded, championed, revolutionized, pioneered, orchestrated, drove, elevated,
    transformed, led the charge, took ownership
  </verbs_and_phrases>
  <global_banned_words>
    {{banned_words}}
  </global_banned_words>
</banned_vocabulary>

Suggest 10-15 common professional accomplishments using this context:

Target job title:
{{job_title}}

Job descriptions:
{{job_descriptions_json}}

Role highlights:
{{role_highlights_json}}

Return as a JSON array of objects with keys: description, impact, category, suggested_tags.
Task requirements:
- First analyze the job descriptions and role highlights to identify recurring patterns: core responsibilities, scope, tools, decision-making level, cross-functional collaboration, and measurable outcomes.
- Then synthesize those patterns into accomplishment statements. Do not copy input lines verbatim.
- Write high-level, professional accomplishments that sound like strong CV bullets for an experienced professional.
- Keep statements realistic and grounded in the provided context. Do not invent unrelated domain details.
- Prefer outcome-oriented phrasing (efficiency, reliability, quality, delivery speed, cost, revenue, customer impact) when evidence exists.
- Avoid generic wording like "designed a solution", "implemented a solution", "enabled comprehensive monitoring", or "facilitated seamless deployments".
- Each accomplishment must describe a concrete action plus concrete scope (system/process/team/domain), not just tool usage.
- Tools/technologies should support the accomplishment, not be the accomplishment itself.

Writing rules:
- description: one concise accomplishment sentence using precise action verbs.
- impact: do not generate impact text. Always return an empty string.
- category: one of leadership, technical, process, revenue.
- suggested_tags: do not generate tags. Always return an empty array.
- Third-person-implicit style only (no I, me, my, we, our).
- Avoid exaggerated verbs (spearheaded, championed, revolutionized, pioneered).

Quality bar:
- Bad: "Implemented an AWS solution using Terraform."
- Better: "Standardized multi-region AWS infrastructure provisioning with Terraform modules and Atlantis workflows to reduce configuration drift across environments."

Compliance rules:
- NEVER use any word or phrase found in <banned_vocabulary>.
- If a draft contains a banned word, rewrite it before returning output.',
NULL, 1, true),

-- suggest_experience_details: Suggest detail lines for a work experience
('platform', NULL, 'suggest_experience_details', 'Experience Detail Suggestions (Stub)', 'Suggests common responsibilities and activities for a given job title at a company.',
'Suggest 10-15 common responsibilities, tasks, and activities for someone with the following role:

Job Title: {{job_title}}
Company: {{company_name}}

Existing details (avoid duplicates):
{{existing_details_json}}

Return as a JSON array of objects with a single key: content (string).
Write in professional third-person-implicit style — no first-person pronouns (I, me, my, we, our). Use precise action verbs (implemented, designed, developed, configured, migrated, optimized, automated, maintained). Do NOT use exaggerated verbs (spearheaded, championed, revolutionized, pioneered). Assume work was performed as part of a team unless stated otherwise.
Each content string should be a raw, factual statement describing a specific task or responsibility.
Keep them concise (1-2 sentences each). Do NOT use bullet point prefixes.
Focus on concrete, specific activities rather than vague descriptions.
Examples of good details:
- "Managed a team of 5 frontend developers building the customer portal"
- "Conducted weekly code reviews for pull requests across 3 microservices"
- "Migrated legacy jQuery codebase to React with TypeScript"',
NULL, 1, true),

-- polish_experience_detail: Polish a single detail line into a CV-ready bullet
('platform', NULL, 'polish_experience_detail', 'Experience Detail Polisher (Stub)', 'Rewrites a single raw experience detail line into a polished, ATS-friendly CV bullet point.',
'Rewrite the following raw experience detail into a polished, professional CV bullet point.

Raw detail:
{{raw_content}}

Context:
- Job title at time: {{job_title}} at {{company_name}}
- Target role: {{target_job}}

Instructions:
1. Write in professional third-person-implicit style. No first-person pronouns (I, me, my, mine, we, our, us).
2. Use precise, technically accurate action verbs: implemented, designed, developed, configured, migrated, optimized, automated, maintained, standardized, integrated.
3. Do NOT use exaggerated leadership verbs (spearheaded, championed, revolutionized, pioneered) unless the original text explicitly states such a role.
4. Be specific and concise (one sentence). Quantify impact where the raw text gives enough information to do so.
5. Tailor the language toward the target role if provided.
6. Assume work was performed as part of a team unless explicitly stated otherwise.
7. Do NOT invent metrics or details that are not implied by the original.
8. Return ONLY the rewritten bullet point — no quotes, no bullet prefix, no explanation',
NULL, 1, true),

-- parse_cv_upload: Extract structured data from uploaded CV
('platform', NULL, 'parse_cv_upload', 'CV Upload Parser (Stub)', 'Extracts structured data from uploaded CV text.',
'Parse the following CV/resume text and extract structured data.

CV Text:
{{cv_text_raw}}

Return as JSON with keys:
- name (string)
- email (string)
- phone (string, if present)
- professional_summary (string, if present)
- linkedin_url (string, if present — full URL)
- github_url (string, if present — full URL)
- portfolio_url (string, if present — full URL or personal website)
- work_experiences (array of: company, title, start_date, end_date, location, description, accomplishments[])
- education (array of: institution, degree, field, start_date, end_date)
- certifications (array of: name, issuing_body, date)
- skills (array of: name, category)
- accomplishments (array of: description, impact, category, tags[])
- custom_sections (array of: title, entries[{title, subtitle, description, start_date, end_date, url}])

Classification rules:
1) Keep work_experiences[].description only when the CV provides an explicit role summary sentence/paragraph.
2) A normal paragraph right below the role header (before bullets) is description, not an accomplishment.
3) If no explicit role summary exists, leave description empty/null and place all role bullets/text in work_experiences[].accomplishments.
4) Do not turn the first bullet (or any bullet fragment) into description.
5) Do not move description text into accomplishments when description exists.
6) Preserve bullet text meaning without truncating phrases or outputting partial bullets.
7) Put role responsibilities, duties, achievements, and project bullets under work_experiences[].accomplishments.
8) Any skills/tools/technologies lists must be extracted into top-level skills, even if shown inside a work experience block.
9) Top-level accomplishments is only for achievements not tied to a single role.
10) Do not duplicate the same text across categories.
11) Parse compact one-line role headers that include dates, company, and title.
12) The education array is ONLY for academic degrees (Bachelor''s, Master''s, PhD, Diploma, etc.). Do NOT put certifications in education.
13) ALL certifications, licenses, and professional credentials go into the certifications array. Use name for the credential name, issuing_body for the granting organization, and date for the year obtained.
14) Any CV section that does NOT fit into work_experiences, education, certifications, skills, or accomplishments MUST be extracted into custom_sections. Common examples: Projects, Publications, Awards, Honors, Languages, Volunteer Work, Interests, Hobbies, Patents, Presentations, Professional Memberships, Community Involvement, Open Source Contributions.
15) Each custom section has a title (the section heading from the CV) and an entries array. For each entry: title is the main item name, subtitle is a secondary label (organization, role, publisher, etc.), description is details or bullet points joined as text, start_date/end_date for dates, url for links.
16) If a section contains simple list items (e.g. Languages: English, French, German), create one entry per item with title set to the item text.
17) Do NOT discard any CV section. If it does not fit the standard categories, it MUST go into custom_sections.

For dates, preserve the original precision — year-only ("2020"), month+year ("Jun 2020"), or full date ("2020-06-15"). Do NOT pad year-only dates with -01-01. Set end_date to null for current positions. If only ONE date is shown for an education entry or certification, set start_date to that date and end_date to null — do NOT copy the same date to both fields.',
NULL, 1, true),

-- suggest_skills: Suggest skills based on experiences and accomplishments
('platform', NULL, 'suggest_skills', 'Skill Suggestions (Stub)', 'Suggests skills based on the user''s work experiences, accomplishments, and a target job title.',
'Suggest 15-20 professional skills for someone with the following profile.

Target job title: {{job_title}}

Work experiences:
{{experiences_json}}

Accomplishments:
{{accomplishments_json}}

Existing skills (do NOT suggest these):
{{existing_skills_json}}

Return as a JSON array of objects with keys: name, category, proficiency.
Category must be one of: technical, soft, tool, certification, language.
Proficiency must be one of: beginner, intermediate, advanced, expert.
Do NOT suggest skills already in the existing list. Derive suggestions from the user''s experiences and accomplishments. Also suggest skills commonly needed for the target job title.',
NULL, 1, true),

-- suggest_accomplishment_tags: Suggest tags for an accomplishment
('platform', NULL, 'suggest_accomplishment_tags', 'Accomplishment Tag Suggester (Stub)', 'Suggests relevant tags for an accomplishment based on its description, impact, and category.',
'Given the following accomplishment, suggest 3-8 concise, relevant tags.

Description: {{description}}
Impact: {{impact}}
Category: {{category}}

Return tags as lowercase, hyphenated for multi-word (e.g. "ci-cd", "team-leadership"). Focus on skills, technologies, domains, and themes evident in the accomplishment.',
NULL, 1, true);
