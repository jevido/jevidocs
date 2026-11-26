package docs

import (
	"strings"
	"testing"
)

func TestProgressAndStats(t *testing.T) {
	src := "<Stats type=\"info\">\n<Stat label=\"Goal\" value=\"500 clubs\" />\n<Stat label=\"Left\" countdown=\"2027-01-01\" />\n<Stat label=\"Now\">\n**120** clubs\n</Stat>\n</Stats>\n\n<Progress value=\"120\" max=\"500\" label=\"Clubs live\" ticks=\"5\" unit=\"clubs\" />\n\n<Progress max=\"500\" label=\"Own domain\">\nCounted on Mondays.\n</Progress>\n"
	r, err := Render(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<div class="fd-stats" data-type="info">`,
		`<div class="fd-stat"><div class="fd-stat-label">Goal</div><div class="fd-stat-value">500 clubs</div></div>`,
		`<span class="fd-countdown" data-to="2027-01-01" data-unit="days"><time datetime="2027-01-01">2027-01-01</time></span>`,
		`<strong>120</strong> clubs`,
		`<span class="fd-progress-value">120 / 500 clubs · 24%</span>`,
		`aria-valuenow="120"`,
		`style="width:24.00%"`,
		`<div class="fd-progress-ticks" aria-hidden="true"><span>0</span><span>100</span><span>200</span><span>300</span><span>400</span><span>500</span></div>`,
		// No value: a dash and an empty bar, not a zero.
		`<span class="fd-progress-value">— / 500</span>`,
		`<div class="fd-progress-caption">`,
		`Counted on Mondays.`,
	} {
		if !strings.Contains(r.HTML, want) {
			t.Errorf("missing %q in\n%s", want, r.HTML)
		}
	}
	if strings.Count(r.HTML, "aria-valuenow") != 1 {
		t.Errorf("an uncounted bar claims a value:\n%s", r.HTML)
	}
}

func TestInlineComponents(t *testing.T) {
	src := "| Part | Status |\n|---|---|\n| Editor | <Badge type=\"done\">Done</Badge> |\n| Mail | <Badge type=\"progress\">**Busy**</Badge> |\n| Other | <Badge>Next</Badge> |\n\nLive in <Countdown to=\"2027-01-01\" unit=\"weeks\" />. Price: <Placeholder>to decide</Placeholder>.\n\nWrite `<Badge type=\"done\">Done</Badge>` to show one.\n\n```md\n<Badge>x</Badge>\n```\n"
	r, err := Render(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<td><span class="fd-badge" data-type="success">Done</span></td>`,
		`<span class="fd-badge" data-type="warn"><strong>Busy</strong></span>`,
		`<span class="fd-badge" data-type="neutral">Next</span>`,
		`data-to="2027-01-01" data-unit="weeks"`,
		`<span class="fd-placeholder">to decide</span>`,
		`<code>&lt;Badge type=&quot;done&quot;&gt;Done&lt;/Badge&gt;</code>`,
		`&lt;Badge&gt;x&lt;/Badge&gt;`,
	} {
		if !strings.Contains(r.HTML, want) {
			t.Errorf("missing %q in\n%s", want, r.HTML)
		}
	}
}

func TestCountdownRefusesABadDate(t *testing.T) {
	r, _ := Render("Due <Countdown to=\"next week\" />.\n")
	if strings.Contains(r.HTML, "data-to") || !strings.Contains(r.HTML, `data-invalid`) {
		t.Errorf("bad date became a countdown: %s", r.HTML)
	}
}
