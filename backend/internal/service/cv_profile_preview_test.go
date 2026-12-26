// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"bytes"
	"html/template"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flaircv/flaircv/backend/internal/repository"
)

func previewPgID() pgtype.UUID {
	return pgtype.UUID{Bytes: uuid.New(), Valid: true}
}

func TestVisibleFilters_DropHiddenItems(t *testing.T) {
	shownJob, hiddenJob := previewPgID(), previewPgID()
	experiences := []repository.WorkExperience{
		{ID: shownJob, JobTitle: "Shown", IsVisible: true},
		{ID: hiddenJob, JobTitle: "Hidden", IsVisible: false},
	}
	details := []repository.ExperienceDetail{
		{ID: previewPgID(), ExperienceID: shownJob, Content: "kept", IsVisible: true},
		{ID: previewPgID(), ExperienceID: shownJob, Content: "hidden highlight", IsVisible: false},
		// Visible highlight of a hidden job: must go with the job.
		{ID: previewPgID(), ExperienceID: hiddenJob, Content: "orphaned by hidden job", IsVisible: true},
	}
	accomplishments := []repository.Accomplishment{
		{ID: previewPgID(), Description: "kept", IsVisible: true},
		{ID: previewPgID(), Description: "hidden", IsVisible: false},
	}

	visibleExps := visibleWorkExperiences(experiences)
	require.Len(t, visibleExps, 1)
	assert.Equal(t, "Shown", visibleExps[0].JobTitle)

	visibleDetails := visibleExperienceDetails(details, visibleExps)
	require.Len(t, visibleDetails, 1)
	assert.Equal(t, "kept", visibleDetails[0].Content)

	visibleAccs := visibleAccomplishments(accomplishments)
	require.Len(t, visibleAccs, 1)
	assert.Equal(t, "kept", visibleAccs[0].Description)
}

func TestAssembleProfilePreview_RendersEverythingAndMarksHidden(t *testing.T) {
	job1, job2 := previewPgID(), previewPgID()
	experiences := []repository.WorkExperience{
		{ID: job1, JobTitle: "Lead", CompanyName: "Acme", StartDate: "2020-01", IsVisible: true},
		{ID: job2, JobTitle: "Dev", CompanyName: "Old Co", StartDate: "2015-01",
			EndDate: pgtype.Text{String: "2019-12", Valid: true}, IsVisible: false},
	}

	// 20 highlights on job1 — more than any generation cap; all must render.
	var details []repository.ExperienceDetail
	for i := 0; i < 20; i++ {
		details = append(details, repository.ExperienceDetail{
			ID: previewPgID(), ExperienceID: job1, Content: "highlight", SortOrder: int32(i),
			IsVisible: i != 3, // the 4th one is hidden
		})
	}
	details = append(details, repository.ExperienceDetail{
		ID: previewPgID(), ExperienceID: job2, Content: "old highlight", IsVisible: true,
	})

	accomplishments := []repository.Accomplishment{
		{ID: previewPgID(), Description: "First", IsVisible: true},
		{ID: previewPgID(), Description: "Second", IsVisible: false},
		{ID: previewPgID(), Description: "Third", IsVisible: true},
	}

	data, meta := assembleProfilePreview(
		repository.GetProfileByUserIDRow{}, false, nil, uuid.New(),
		accomplishments, experiences, details, nil, nil, nil,
	)

	// Nothing is left out — hidden job, hidden highlight and hidden
	// accomplishment are all still rendered.
	require.Len(t, data.Experience, 2)
	assert.Len(t, data.Experience[0].Bullets, 20)
	assert.Len(t, data.Experience[1].Bullets, 1)
	assert.Equal(t, []string{"First", "Second", "Third"}, data.Accomplishments)

	// Meta identifies each job by its profile ID, in render order.
	assert.Equal(t, uuid.UUID(job1.Bytes), meta.Experiences[0].ID)
	assert.Equal(t, uuid.UUID(job2.Bytes), meta.Experiences[1].ID)

	// Meta is index-aligned with the rendered output and marks hidden items.
	require.Len(t, meta.Experiences, 2)
	assert.False(t, meta.Experiences[0].Hidden)
	assert.True(t, meta.Experiences[1].Hidden)
	require.Len(t, meta.Experiences[0].Details, len(data.Experience[0].Bullets))
	for i, d := range meta.Experiences[0].Details {
		assert.Equal(t, i == 3, d.Hidden, "detail %d", i)
		assert.Equal(t, uuid.UUID(details[i].ID.Bytes), d.ID)
	}
	require.Len(t, meta.Accomplishments, len(data.Accomplishments))
	assert.Equal(t, []bool{false, true, false}, []bool{
		meta.Accomplishments[0].Hidden, meta.Accomplishments[1].Hidden, meta.Accomplishments[2].Hidden,
	})
}

func TestAssembleProfilePreview_EmptyProfile(t *testing.T) {
	data, meta := assembleProfilePreview(
		repository.GetProfileByUserIDRow{}, false, nil, uuid.New(),
		nil, nil, nil, nil, nil, nil,
	)
	assert.Empty(t, data.Experience)
	assert.Empty(t, data.Accomplishments)
	assert.NotNil(t, meta.Experiences)
	assert.NotNil(t, meta.Accomplishments)
}

func TestVisibleOrDefault_AbsentFlagMeansVisible(t *testing.T) {
	assert.True(t, visibleOrDefault(nil), "archives written before the flag existed import as visible")
	assert.True(t, visibleOrDefault(boolPtr(true)))
	assert.False(t, visibleOrDefault(boolPtr(false)))
}

// decodePreviewMarks returns the (kind, index, sub) triples of every marker
// in s, in order. It mirrors the frontend decoder.
func decodePreviewMarks(s string) [][3]int {
	var marks [][3]int
	const width = previewMarkBits + 1 // boundary + payload
	runes := []rune(s)
	for i := 0; i+width < len(runes); i++ {
		if runes[i] != previewMarkBoundary || runes[i+width] != previewMarkBoundary {
			continue
		}
		value, ok := 0, true
		for _, r := range runes[i+1 : i+width] {
			switch r {
			case previewMarkZero:
				value <<= 1
			case previewMarkOne:
				value = value<<1 | 1
			default:
				ok = false
			}
		}
		if ok {
			marks = append(marks, [3]int{value >> 20, value >> 10 & 0x3ff, value & 0x3ff})
			i += width
		}
	}
	return marks
}

func TestPreviewMark_Encoding(t *testing.T) {
	// Fixed vector shared with the frontend decoder test:
	// kind 4 (highlight), index 1, sub 17 -> 0100 0000000001 0000010001.
	want := "\u2063" +
		"\u200B\u200C\u200B\u200B" +
		"\u200B\u200B\u200B\u200B\u200B\u200B\u200B\u200B\u200B\u200C" +
		"\u200B\u200B\u200B\u200B\u200B\u200C\u200B\u200B\u200B\u200C" +
		"\u2063"
	assert.Equal(t, want, previewMark(previewMarkHighlight, 1, 17))
	assert.Equal(t, [][3]int{{4, 1, 17}}, decodePreviewMarks(previewMark(4, 1, 17)))
	// The widest kind still round-trips.
	assert.Equal(t, [][3]int{{previewMarkCustomEntry, 1023, 1023}},
		decodePreviewMarks(previewMark(previewMarkCustomEntry, 1023, 1023)))

	// Indices that do not fit are left unmarked rather than wrapped.
	assert.Equal(t, "", previewMark(previewMarkHighlight, 1024, 0))
	assert.Equal(t, "", previewMark(previewMarkHighlight, 0, 1024))
}

// The preview must work with any template, including ones that carry no
// special markup: the markers travel in the data and survive html/template.
func TestMarkProfilePreview_SurvivesAnyTemplate(t *testing.T) {
	data := CVData{
		Contact:         ContactInfo{Name: "Ada <Lovelace>"},
		Summary:         "Summary & more",
		Accomplishments: []string{"First", "Second"},
		Experience: []ExperienceEntry{
			{Title: "Lead", Company: "Acme", Bullets: []string{"b0", "b1", "b2"}},
			{Title: "", Company: "Untitled Co", Bullets: nil},
		},
		Skills:         []SkillGroup{{Category: "Cloud", Items: "AWS"}},
		Education:      []EducationEntry{{Degree: "BSc"}, {Institution: "No-degree School"}},
		Certifications: []CertificationEntry{{Name: "CKA"}, {Name: "PMP"}},
		CustomSections: []CustomSectionBlock{
			{Title: "Talks", Entries: []CustomSectionEntryView{{Title: "GopherCon"}, {Subtitle: "Untitled talk", URL: "https://example.com"}}},
			{Title: "Patents"},
		},
	}
	markProfilePreview(&data)

	// A plain template with no data- attributes at all.
	const plain = `<html><head><title>{{.Contact.Name}}</title></head><body>
<h1>{{.Contact.Name}}</h1>{{if .Summary}}<p>{{.Summary}}</p>{{end}}
{{range .Accomplishments}}<p>{{.}}</p>{{end}}
{{range .Experience}}<h3>{{.Title}} {{.Company}}</h3>{{range .Bullets}}<div>{{.}}</div>{{end}}{{end}}
{{range .Skills}}<b>{{.Category}}</b> {{.Items}}{{end}}
{{range .Education}}<i>{{.Degree}}{{.Institution}}</i>{{end}}
{{range .Certifications}}<u>{{.Name}}</u>{{end}}
{{range .CustomSections}}<h2>{{.Title}}</h2>{{range .Entries}}<p><a href="{{.URL}}">{{.Title}}</a>{{.Subtitle}}</p>{{end}}{{end}}
</body></html>`
	tmpl, err := template.New("plain").Parse(plain)
	require.NoError(t, err)
	var buf bytes.Buffer
	require.NoError(t, tmpl.Execute(&buf, data))
	html := buf.String()

	// Only the body counts (the name is also in <title>).
	body := html[strings.Index(html, "<body>"):]
	assert.Equal(t, [][3]int{
		{previewMarkProfile, 0, 0},
		{previewMarkSummary, 0, 0},
		{previewMarkAccomplishment, 0, 0},
		{previewMarkAccomplishment, 1, 0},
		{previewMarkExperience, 0, 0},
		{previewMarkHighlight, 0, 0},
		{previewMarkHighlight, 0, 1},
		{previewMarkHighlight, 0, 2},
		{previewMarkExperience, 1, 0}, // falls back to the company when there is no title
		{previewMarkSkills, 0, 0},
		{previewMarkEducation, 0, 0},
		{previewMarkEducation, 1, 0}, // falls back to the institution
		{previewMarkCertification, 0, 0},
		{previewMarkCertification, 1, 0},
		{previewMarkCustomSection, 0, 0},
		{previewMarkCustomEntry, 0, 0},
		{previewMarkCustomEntry, 0, 1}, // falls back to the subtitle
		{previewMarkCustomSection, 1, 0},
	}, decodePreviewMarks(body))

	// URLs are never marked: they end up in an href.
	assert.Contains(t, html, `href="https://example.com"`)

	// The visible text is unchanged apart from the invisible prefix.
	assert.Contains(t, html, "Ada &lt;Lovelace&gt;")
	assert.Contains(t, html, "Summary &amp; more")
}

func TestMarkProfilePreview_LeavesEmptyFieldsEmpty(t *testing.T) {
	data := CVData{Experience: []ExperienceEntry{{}}}
	markProfilePreview(&data)
	// {{if .Summary}} / {{if .Contact.Name}} must stay false for an empty profile.
	assert.Equal(t, "", data.Summary)
	assert.Equal(t, "", data.Contact.Name)
	assert.Equal(t, "", data.Experience[0].Title)
	assert.Equal(t, "", data.Experience[0].Company)
}

// Skills, education and certifications are assembled as Go-typed values
// (structs, []string). The preview must normalize them the way a stored,
// generated CV is normalized, or these sections vanish from the render.
func TestAssembleProfilePreview_IncludesSkillsEducationAndCertifications(t *testing.T) {
	skills := []repository.Skill{
		{ID: previewPgID(), Name: "Go", Category: "Languages"},
		{ID: previewPgID(), Name: "TypeScript", Category: "Languages"},
		{ID: previewPgID(), Name: "PostgreSQL", Category: "Databases"},
	}
	education := []repository.Education{
		{
			ID:          previewPgID(),
			Institution: "MIT",
			Degree:      pgtype.Text{String: "BSc Computer Science", Valid: true},
			StartDate:   pgtype.Text{String: "2010-09", Valid: true},
			EndDate:     pgtype.Text{String: "2014-06", Valid: true},
		},
		{
			ID:              previewPgID(),
			Institution:     "AWS",
			Degree:          pgtype.Text{String: "Solutions Architect", Valid: true},
			IsCertification: true,
			StartDate:       pgtype.Text{String: "2021-03", Valid: true},
		},
	}

	data, _ := assembleProfilePreview(
		repository.GetProfileByUserIDRow{}, false, nil, uuid.New(),
		nil, nil, nil, skills, education, nil,
	)

	require.Len(t, data.Skills, 2)
	assert.Equal(t, "Go, TypeScript", data.Skills[0].Items)
	assert.Equal(t, "PostgreSQL", data.Skills[1].Items)

	require.Len(t, data.Education, 1)
	assert.Equal(t, "BSc Computer Science", data.Education[0].Degree)
	assert.Equal(t, "MIT", data.Education[0].Institution)
	assert.NotEmpty(t, data.Education[0].DateRange)

	require.Len(t, data.Certifications, 1)
	assert.Equal(t, "Solutions Architect", data.Certifications[0].Name)
	assert.Equal(t, "AWS", data.Certifications[0].IssuingBody)
}

func TestAssembleProfilePreview_MetaForEducationCertificationsAndCustomSections(t *testing.T) {
	degree := func(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }
	shownEdu, hiddenEdu := previewPgID(), previewPgID()
	shownCert, hiddenCert := previewPgID(), previewPgID()
	education := []repository.Education{
		{ID: shownEdu, Institution: "MIT", Degree: degree("BSc"), IsVisible: true},
		{ID: hiddenEdu, Institution: "Night school", IsVisible: false},
		{ID: shownCert, Institution: "AWS", Degree: degree("SAA"), IsCertification: true, IsVisible: true},
		// No name: not rendered, so it must not take a meta slot either.
		{ID: previewPgID(), Institution: "Nameless", IsCertification: true, IsVisible: true},
		{ID: hiddenCert, Institution: "PMI", Degree: degree("PMP"), IsCertification: true, IsVisible: false},
	}

	talksID, hiddenSectionID := uuid.New(), uuid.New()
	shownEntry, hiddenEntry := uuid.New(), uuid.New()
	customSections := []CustomSectionWithEntries{
		{
			Section: CustomSectionData{ID: talksID, Title: "Talks", IsVisible: true},
			Entries: []CustomSectionEntryData{
				{ID: shownEntry, Title: "GopherCon", IsVisible: true},
				{ID: hiddenEntry, Title: "Meetup", IsVisible: false},
			},
		},
		{
			Section: CustomSectionData{ID: hiddenSectionID, Title: "Hobbies", IsVisible: false},
			Entries: []CustomSectionEntryData{{ID: uuid.New(), Title: "Chess", IsVisible: true}},
		},
	}

	data, meta := assembleProfilePreview(
		repository.GetProfileByUserIDRow{}, false, nil, uuid.New(),
		nil, nil, nil, nil, education, customSections,
	)

	// Everything is rendered, hidden or not.
	require.Len(t, data.Education, 2)
	require.Len(t, data.Certifications, 2)
	require.Len(t, data.CustomSections, 2)
	require.Len(t, data.CustomSections[0].Entries, 2)

	// Meta is index-aligned with the rendered lists.
	require.Len(t, meta.Education, len(data.Education))
	assert.Equal(t, ProfilePreviewItem{ID: uuid.UUID(shownEdu.Bytes), Hidden: false}, meta.Education[0])
	assert.Equal(t, ProfilePreviewItem{ID: uuid.UUID(hiddenEdu.Bytes), Hidden: true}, meta.Education[1])

	require.Len(t, meta.Certifications, len(data.Certifications))
	assert.Equal(t, ProfilePreviewItem{ID: uuid.UUID(shownCert.Bytes), Hidden: false}, meta.Certifications[0])
	assert.Equal(t, ProfilePreviewItem{ID: uuid.UUID(hiddenCert.Bytes), Hidden: true}, meta.Certifications[1])

	require.Len(t, meta.CustomSections, 2)
	assert.Equal(t, talksID, meta.CustomSections[0].ID)
	assert.False(t, meta.CustomSections[0].Hidden)
	assert.Equal(t, []ProfilePreviewItem{
		{ID: shownEntry, Hidden: false},
		{ID: hiddenEntry, Hidden: true},
	}, meta.CustomSections[0].Entries)
	assert.Equal(t, hiddenSectionID, meta.CustomSections[1].ID)
	assert.True(t, meta.CustomSections[1].Hidden)
}

func TestVisibleEducation_DropsHiddenEntries(t *testing.T) {
	rows := []repository.Education{
		{ID: previewPgID(), Institution: "Kept", IsVisible: true},
		{ID: previewPgID(), Institution: "Hidden", IsVisible: false},
		{ID: previewPgID(), Institution: "Kept cert", IsCertification: true, IsVisible: true},
	}
	visible := visibleEducation(rows)
	require.Len(t, visible, 2)
	assert.Equal(t, "Kept", visible[0].Institution)
	assert.Equal(t, "Kept cert", visible[1].Institution)
}
