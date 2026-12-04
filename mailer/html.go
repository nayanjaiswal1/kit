package mailer

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const (
	colorAccent = "#9D3F02"
	colorInk    = "#2A1A10"
	colorMuted  = "#7A6552"
	colorRule   = "#F6DFC3"
	colorPage   = "#FFFFFF"
	colorCode   = "#F1EEEA"
	colorCard   = "#FFFFFF"
	colorTrack  = "#F3E6D3"
)

const tagline = "Learn it. Revise it. Own it."

const (
	headingPrefix = "## "

	UnsubscribeFooterPrefix = "Unsubscribe: "
	unsubscribeText         = "Unsubscribe"
	bulletPrefix            = "- "
	noteIndent              = "    "
	checkOpen               = "[ ] "
	checkDone               = "[x] "
)

const darkCSS = `@media (prefers-color-scheme:dark){` +
	`.mf-page{background:#1B1410!important}` +
	`.mf-card{background:#261C15!important;color:#F3E6D8!important}` +
	`.mf-accent{color:#F0A15E!important}` +
	`.mf-muted{color:#B9A48F!important}` +
	`.mf-h2{color:#F0A15E!important;border-color:#3A2C21!important}` +
	`.mf-foot{border-color:#3A2C21!important}` +
	`.mf-code{background:#3A2C21!important}` +
	`.mf-callout{border-color:#F0A15E!important}` +
	`.mf-box{border-color:#B9A48F!important}` +
	`.mf-boxdone{background:#F0A15E!important;color:#1B1410!important}` +
	`.mf-track{background:#3A2C21!important}` +
	`.mf-fill,.mf-btn{background:#F0A15E!important}` +
	`.mf-btn{color:#1B1410!important}}`

var (
	linkRE      = regexp.MustCompile(`https?://[^\s<>"]+`)
	labelLinkRE = regexp.MustCompile(`^(.+?): (https?://[^\s<>"]+)$`)
	codeRE      = regexp.MustCompile("`([^`]+)`")

	progressRE = regexp.MustCompile(`^(Day \d+): (\d+) of (\d+) planned items done today\.$`)
)

var logoURL string

func SetLogoURL(frontendURL string) {
	logoURL = strings.TrimRight(frontendURL, "/") + "/email-logo.png"
}

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

func inline(s string) string {
	s = htmlEscaper.Replace(s)
	s = codeRE.ReplaceAllString(s, `<code class="mf-code" style="background:`+colorCode+`;padding:1px 5px;border-radius:4px;font-family:Consolas,Menlo,monospace;font-size:13px">$1</code>`)
	return linkRE.ReplaceAllString(s, `<a href="$0" class="mf-accent" style="color:`+colorAccent+`;word-break:break-all">$0</a>`)
}

func htmlBody(brand, body string) string {
	var out strings.Builder
	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(body, "\r\n", "\n")), "\n")
	sectioned := strings.Contains(body, "\n"+headingPrefix) || strings.HasPrefix(body, headingPrefix)

	footer := ""
	if n := len(lines); n > 0 && strings.HasPrefix(lines[n-1], UnsubscribeFooterPrefix) {
		footer = strings.TrimPrefix(lines[n-1], UnsubscribeFooterPrefix)
		lines = lines[:n-1]
	}

	var para []string
	first := true
	flushPara := func() {
		if len(para) == 0 {
			return
		}
		style := "margin:0 0 12px;"
		if first && sectioned {
			style = "margin:0;font-size:20px;line-height:1.35;font-weight:700;"
		}
		out.WriteString(`<p style="` + style + `">` + strings.Join(para, "<br>") + `</p>`)
		para, first = nil, false
	}
	listItem := func(mark, text string) {
		out.WriteString(`<table role="presentation" style="border-collapse:collapse;margin:0 0 6px"><tr>` +
			`<td valign="top" style="width:18px;padding:2px 0 0">` + mark + `</td><td style="padding:0">` + text + `</td></tr></table>`)
	}

	for i, raw := range lines {
		line := strings.TrimRight(raw, " \t")
		switch {
		case line == "":
			flushPara()
		case strings.HasPrefix(line, headingPrefix):
			flushPara()
			spacing := "margin:16px 0 8px;padding-top:16px;border-top:1px solid " + colorRule + ";"
			if i == 0 {
				spacing = "margin:0 0 10px;"
			}
			out.WriteString(`<h2 class="mf-h2" style="` + spacing + `font-size:13px;letter-spacing:.06em;text-transform:uppercase;color:` + colorAccent + `">` + inline(strings.TrimPrefix(line, headingPrefix)) + `</h2>`)
			first = false
		case strings.HasPrefix(line, noteIndent):

			flushPara()
			out.WriteString(`<div class="mf-muted" style="margin:-2px 0 8px 18px;font-size:13px;color:` + colorMuted + `;font-style:italic">` + inline(strings.TrimSpace(line)) + `</div>`)
		case strings.HasPrefix(line, bulletPrefix):
			flushPara()
			listItem(bullet(strings.TrimPrefix(line, bulletPrefix)))
		case progressRE.MatchString(line):
			flushPara()
			out.WriteString(progress(progressRE.FindStringSubmatch(line)))
		case labelLinkRE.MatchString(line):
			flushPara()
			m := labelLinkRE.FindStringSubmatch(line)
			out.WriteString(button(m[1], m[2]))
		case strings.HasSuffix(line, ":") && !strings.Contains(line, "://"):
			flushPara()
			out.WriteString(`<div class="mf-muted" style="margin:14px 0 6px;font-size:13px;font-weight:700;color:` + colorMuted + `">` + inline(line) + `</div>`)
		case strings.HasSuffix(line, "?"):
			flushPara()
			out.WriteString(`<div class="mf-callout" style="margin:0 0 12px;padding:10px 14px;border-left:4px solid ` + colorAccent + `;font-size:16px">` + inline(line) + `</div>`)
		default:
			para = append(para, inline(line))
		}
	}
	flushPara()

	header := `<span style="display:inline-block;vertical-align:middle"><span class="mf-accent" style="font-size:22px;font-weight:700;line-height:1.2;color:` + colorAccent + `">` + htmlEscaper.Replace(brand) + `</span><br>` +
		`<span class="mf-muted" style="font-size:12px;letter-spacing:.04em;color:` + colorMuted + `">` + tagline + `</span></span>`
	if logoURL != "" {
		header = `<img src="` + logoURL + `" width="44" height="44" alt="" style="vertical-align:middle;margin-right:12px;border-radius:10px">` + header
	}
	foot := ""
	if footer != "" {
		foot = `<div class="mf-foot" style="margin-top:24px;padding-top:16px;border-top:1px solid ` + colorRule + `;font-size:12px;line-height:1.5;color:` + colorMuted + `">` +
			`You are receiving this because you turned on this email in ` + htmlEscaper.Replace(brand) + `. ` +
			`<a href="` + htmlEscaper.Replace(footer) + `" class="mf-muted" style="color:` + colorMuted + `;text-decoration:underline">` + unsubscribeText + `</a></div>`
	}
	return `<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="color-scheme" content="light dark"><meta name="supported-color-schemes" content="light dark"><style>` + darkCSS + `</style></head>` +
		`<body class="mf-page" style="margin:0;background:` + colorPage + `;font-family:Arial,Helvetica,sans-serif">` +
		`<div class="mf-page" style="max-width:560px;margin:0 auto;padding:12px">` +
		`<div style="padding:4px 0 20px">` + header + `</div>` +
		`<div class="mf-card" style="background:` + colorCard + `;border-radius:14px;padding:8px 0 12px;font-size:15px;line-height:1.6;color:` + colorInk + `">` +
		out.String() + foot + `</div></div></body></html>`
}

func bullet(s string) (mark, text string) {
	switch {
	case strings.HasPrefix(s, checkOpen):
		return checkbox(false), inline(strings.TrimPrefix(s, checkOpen))
	case strings.HasPrefix(s, checkDone):
		return checkbox(true), inline(strings.TrimPrefix(s, checkDone))
	}
	return `<span class="mf-accent" style="color:` + colorAccent + `;font-size:16px;line-height:16px">&bull;</span>`, inline(s)
}

func checkbox(done bool) string {
	if done {
		return `<span class="mf-boxdone" style="display:inline-block;width:16px;height:16px;line-height:16px;text-align:center;border-radius:4px;background:` + colorAccent + `;color:#FFFFFF;font-size:11px;font-weight:700">&#10003;</span>`
	}
	return `<span class="mf-box" style="display:inline-block;width:13px;height:13px;border:1.5px solid ` + colorMuted + `;border-radius:4px"></span>`
}

func progress(m []string) string {
	done, _ := strconv.Atoi(m[2])
	total, _ := strconv.Atoi(m[3])
	pct := 0
	if total > 0 {
		pct = done * 100 / total
	}
	return fmt.Sprintf(`<div style="margin:0 0 10px"><div style="font-size:14px;margin-bottom:6px"><b>%s</b> &middot; %d of %d planned items done today</div>`+
		`<div class="mf-track" style="height:8px;background:%s;border-radius:4px"><div class="mf-fill" style="width:%d%%;height:8px;background:%s;border-radius:4px"></div></div></div>`,
		htmlEscaper.Replace(m[1]), done, total, colorTrack, pct, colorAccent)
}

func button(label, url string) string {
	return `<p style="margin:0 0 14px"><a href="` + htmlEscaper.Replace(url) + `" class="mf-btn" style="display:inline-block;padding:10px 18px;background:` + colorAccent +
		`;color:#FFFFFF;text-decoration:none;border-radius:8px;font-weight:700;font-size:14px">` + inline(label) + `</a></p>`
}
