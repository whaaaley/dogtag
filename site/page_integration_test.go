package main

import (
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// frames shows one page at every width, narrower than a browser's own window can be, and gathers in its title what each one says.
const frames = `<!doctype html><title>waiting</title><script>
const said = []
addEventListener('message', (event) => {
  said.push(event.data)
  if (said.length === document.querySelectorAll('iframe').length) document.title = 'measured ' + JSON.stringify(said)
})</script>`

// measure says what stands wrong on the page to the page around it.
const measure = `<script>addEventListener('load', async () => {
  await document.fonts.ready
  const wrong = []
  const wide = innerWidth > 704
  const labels = document.querySelectorAll(wide ? 'th, td:first-child, a, footer h2, footer p, .part b, .part i' : 'header a, footer a, footer h2, .part b, .part i')
  for (const label of labels) {
    const range = document.createRange()
    range.selectNodeContents(label)
    const lines = new Set([...range.getClientRects()].filter((box) => box.width > 0).map((box) => Math.round(box.bottom / 8)))
    if (label.getBoundingClientRect().height > 0 && Math.max(...lines) - Math.min(...lines) > 1) wrong.push('wraps: ' + label.textContent)
  }
  // On a phone a link in the text may wrap only when it is wider than its column.
  if (!wide) for (const link of document.querySelectorAll('main a')) {
    const high = link.getBoundingClientRect().height
    link.style.whiteSpace = 'nowrap'
    if (link.getBoundingClientRect().height < high && link.scrollWidth <= link.parentElement.clientWidth) wrong.push('wraps: ' + link.textContent)
    link.style.whiteSpace = ''
  }
  if (new Set([...document.querySelectorAll('.part')].map((part) => part.getBoundingClientRect().top)).size > 1) wrong.push('the name taken apart stands on two lines')
  if (document.documentElement.scrollWidth > innerWidth) wrong.push('the page is wider than the window')
  for (const table of document.querySelectorAll('table')) if (table.getBoundingClientRect().right > document.querySelector('main').getBoundingClientRect().right + 1) wrong.push('a table is cut off')
  parent.postMessage({ width: innerWidth, labels: labels.length, wrong }, '*')
})</script>`

func TestNoLabelWraps(t *testing.T) {
	browser := ""
	for _, name := range []string{"google-chrome", "chromium", "chromium-browser"} {
		if path, err := exec.LookPath(name); err == nil {
			browser = path
			break
		}
	}
	if browser == "" {
		if os.Getenv("CI") != "" && runtime.GOOS == "linux" {
			t.Fatal("no Chrome or Chromium on this computer")
		}
		t.Skip("needs Chrome or Chromium")
	}
	folder := t.TempDir()
	if err := build("..", folder); err != nil {
		t.Fatal(err)
	}
	title := regexp.MustCompile(`<title>measured (.*?)</title>`)
	for _, file := range []string{"index.html", "dogtag.html"} {
		page := filepath.Join(folder, file)
		text, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(page, []byte(strings.Replace(string(text), "</body>", measure+"</body>", 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		widths := []int{320, 360, 500, 1280, 1700}
		around := frames
		for _, width := range widths {
			around += fmt.Sprintf(`<iframe src="%s" style="display:block;border:0;width:%dpx;height:1000px"></iframe>`, file, width)
		}
		outside := filepath.Join(folder, "frames.html")
		if err := os.WriteFile(outside, []byte(around), 0o644); err != nil {
			t.Fatal(err)
		}
		// A path on Windows begins with its drive, and the one in an address with a slash.
		address := url.URL{Scheme: "file", Path: "/" + strings.TrimPrefix(filepath.ToSlash(outside), "/")}
		out, err := exec.Command(browser, "--headless=new", "--disable-gpu", "--no-sandbox", "--hide-scrollbars", "--allow-file-access-from-files",
			"--user-data-dir="+t.TempDir(), "--window-size=1800,1000", "--virtual-time-budget=5000", "--dump-dom", address.String()).Output()
		if err != nil {
			t.Fatal(err)
		}
		found := title.FindSubmatch(out)
		if found == nil {
			t.Fatalf("%s was not measured at every width", file)
		}
		var said []struct {
			Width, Labels int
			Wrong         []string
		}
		if err := json.Unmarshal([]byte(html.UnescapeString(string(found[1]))), &said); err != nil {
			t.Fatal(err)
		}
		var measured []int
		for _, page := range said {
			measured = append(measured, page.Width)
			if page.Labels == 0 {
				t.Errorf("%s at %d px: no label was measured", file, page.Width)
			}
			for _, wrong := range page.Wrong {
				t.Errorf("%s at %d px: %s", file, page.Width, wrong)
			}
		}
		slices.Sort(measured)
		if !slices.Equal(measured, widths) {
			t.Errorf("%s was measured at %v px, not at %v", file, measured, widths)
		}
	}
}
