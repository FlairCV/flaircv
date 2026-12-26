// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package email

import (
	"bytes"
	"fmt"
	htmltemplate "html/template"
	texttemplate "text/template"
)

// Template names for transactional emails.
const (
	TemplateWelcome            = "welcome"
	TemplatePasswordReset      = "password_reset"
	TemplateGenerationComplete = "generation_complete"
	TemplateEmailVerification  = "email_verification"
	TemplateCreditExpiring     = "credit_expiring"
	TemplateCreditsExpired     = "credits_expired"
)

// GenerationCompleteData holds template data for generation completion emails.
type GenerationCompleteData struct {
	JobTitle    string
	CompanyName string
	CVURL       string
	AppName     string
}

// BuildGenerationCompleteEmail constructs a CV generation completion email.
func BuildGenerationCompleteEmail(to string, data GenerationCompleteData) (Message, error) {
	if data.AppName == "" {
		data.AppName = "FlairCV"
	}

	subject := fmt.Sprintf("Your CV for %s at %s is ready", data.JobTitle, data.CompanyName)

	text, err := renderTextTemplate(generationCompleteTextTpl, data)
	if err != nil {
		return Message{}, fmt.Errorf("rendering generation complete text: %w", err)
	}

	html, err := renderHTMLTemplate(generationCompleteHTMLTpl, data)
	if err != nil {
		return Message{}, fmt.Errorf("rendering generation complete HTML: %w", err)
	}

	return Message{To: to, Subject: subject, Text: text, HTML: html}, nil
}

// --- Template rendering helpers ---

func renderTextTemplate(tpl string, data interface{}) (string, error) {
	t, err := texttemplate.New("email").Parse(tpl)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func renderHTMLTemplate(tpl string, data interface{}) (string, error) {
	t, err := htmltemplate.New("email").Parse(tpl)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

const generationCompleteTextTpl = `Your CV is ready!

Your tailored CV for {{.JobTitle}} at {{.CompanyName}} has been generated.

View and download your CV:
{{.CVURL}}

Good luck with your application!

— The {{.AppName}} Team`

// ---------------------------------------------------------------------------
// Shared HTML email layout
// ---------------------------------------------------------------------------
// Design system: matches the FlairCV app — Inter font, Zinc neutrals,
// Indigo (#4f46e5) primary accent, clean card on light gray background.
//
// The layout is a single Go template. Each email type provides its own
// template that embeds this layout via emailHTMLLayout() wrapper.
// ---------------------------------------------------------------------------

// emailHTMLLayout wraps inner content in the shared chrome.
// Parameters use {{.Content}} as a raw HTML block injected by each template.
const layoutPrefix = `<!DOCTYPE html>
<html lang="en" xmlns="http://www.w3.org/1999/xhtml">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <meta name="color-scheme" content="light" />
  <meta name="supported-color-schemes" content="light" />
  <title>{{.AppName}}</title>
  <!--[if mso]><style>table,td{font-family:Arial,Helvetica,sans-serif!important}</style><![endif]-->
</head>
<body style="margin:0;padding:0;background-color:#f4f4f5;-webkit-font-smoothing:antialiased;-moz-osx-font-smoothing:grayscale;">
  <!-- Outer wrapper — gray background -->
  <table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background-color:#f4f4f5;">
    <tr>
      <td align="center" style="padding:40px 16px;">

        <!-- Logo row -->
        <table role="presentation" width="520" cellpadding="0" cellspacing="0" border="0" style="max-width:520px;width:100%;">
          <tr>
            <td align="center" style="padding-bottom:24px;">
              <table role="presentation" cellpadding="0" cellspacing="0" border="0">
                <tr>
                  <td style="vertical-align:middle;padding-right:8px;">
                    <div style="width:28px;height:28px;background-color:rgba(79,70,229,0.1);border-radius:8px;text-align:center;line-height:28px;font-size:14px;color:#4f46e5;">&#9998;</div>
                  </td>
                  <td style="vertical-align:middle;font-family:'Inter',-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;font-size:18px;font-weight:600;color:#18181b;letter-spacing:-0.02em;">
                    {{.AppName}}
                  </td>
                </tr>
              </table>
            </td>
          </tr>
        </table>

        <!-- Card -->
        <table role="presentation" width="520" cellpadding="0" cellspacing="0" border="0" style="max-width:520px;width:100%;background-color:#ffffff;border-radius:12px;border:1px solid rgba(161,161,170,0.2);box-shadow:0 1px 3px rgba(0,0,0,0.04);">
          <tr>
            <td style="padding:36px 32px;">`

const layoutSuffix = `</td>
          </tr>
        </table>

        <!-- Footer -->
        <table role="presentation" width="520" cellpadding="0" cellspacing="0" border="0" style="max-width:520px;width:100%;">
          <tr>
            <td align="center" style="padding-top:24px;font-family:'Inter',-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;font-size:12px;line-height:1.5;color:#a1a1aa;">
              Sent by {{.AppName}}<br/>
              You received this email because of your account activity.
            </td>
          </tr>
        </table>

      </td>
    </tr>
  </table>
</body>
</html>`

var generationCompleteHTMLTpl = layoutPrefix + `
              <!-- Heading -->
              <h1 style="margin:0 0 8px;font-family:'Inter',-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;font-size:20px;font-weight:600;color:#18181b;letter-spacing:-0.01em;">
                Your CV is ready
              </h1>
              <p style="margin:0 0 24px;font-family:'Inter',-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;font-size:14px;line-height:1.6;color:#71717a;">
                Your tailored CV has been generated.
              </p>

              <!-- Divider -->
              <hr style="border:none;border-top:1px solid #f4f4f5;margin:0 0 24px;" />

              <!-- Job detail card -->
              <table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background-color:#fafafa;border-radius:8px;border:1px solid #f4f4f5;margin-bottom:28px;">
                <tr>
                  <td style="padding:16px 20px;">
                    <p style="margin:0 0 2px;font-family:'Inter',-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;font-size:15px;font-weight:600;color:#18181b;">
                      {{.JobTitle}}
                    </p>
                    <p style="margin:0;font-family:'Inter',-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;font-size:13px;color:#71717a;">
                      {{.CompanyName}}
                    </p>
                  </td>
                </tr>
              </table>

              <p style="margin:0 0 28px;font-family:'Inter',-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;font-size:14px;line-height:1.7;color:#3f3f46;">
                View and download your CV to submit with your application. Good luck!
              </p>

              <!-- CTA button -->
              <table role="presentation" cellpadding="0" cellspacing="0" border="0">
                <tr>
                  <td align="center" style="border-radius:8px;background-color:#4f46e5;">
                    <a href="{{.CVURL}}" target="_blank" style="display:inline-block;padding:11px 24px;font-family:'Inter',-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;font-size:14px;font-weight:500;color:#ffffff;text-decoration:none;border-radius:8px;">
                      View CV
                    </a>
                  </td>
                </tr>
              </table>
` + layoutSuffix

// lowCreditHTMLTpl and lowCreditTextTpl are defined in
// templates_enterprise.go (enterprise-only).
