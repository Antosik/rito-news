package riotgames

import (
	"strings"
	"testing"
)

func TestJobsResponse(t *testing.T) {
	t.Parallel()

	const link = "https://www.riotgames.com/en/work-with-us"
	client := JobsClient{Locale: "en"}
	for _, path := range []string{"/j/8250894", "/en/j/8250894", "https://www.riotgames.com/en/j/8250894"} {
		page := `<div class="js-job-list-wrapper" data-props='{"jobs":[{
			"title":"Engineer","url":"` + path + `","officeId":"884","craftId":"information-security-group"
		}]}'></div>`
		jobs, err := client.parseJobs(strings.NewReader(page), link)
		if err != nil || len(jobs) != 1 {
			t.Fatalf("parseJobs(%q): %v, %v", path, jobs, err)
		}
		job := jobs[0]
		if job.UID != "48d7ab40-325d-33b9-879c-d5d39fb68b45" ||
			job.URL != "https://www.riotgames.com/en/j/8250894" ||
			job.Craft.More != link+"#craft=information-security-group" || job.Office.More != link+"#office=884" {
			t.Errorf("unexpected job: %+v", job)
		}
	}
}

func TestJobsSchema(t *testing.T) {
	t.Parallel()

	client := JobsClient{Locale: "en"}
	for _, props := range []string{
		`{}`, `{"jobs":null}`, `{"jobs":{}}`, `{"jobs":[{}]}`, `{"jobs":[{"title":"Test","url":"/"}]}`,
		`{"jobs":[{"title":"Test","url":"https://example.com/j/123"}]}`,
		`{"jobs":[{"title":"Test","url":"j/%zz"}]}`,
	} {
		page := `<div class="js-job-list-wrapper" data-props='` + props + `'></div>`
		if _, err := client.parseJobs(strings.NewReader(page), ""); err == nil {
			t.Errorf("accepted invalid jobs response: %s", props)
		}
	}

	page := `<div class="js-job-list-wrapper" data-props="{&quot;jobs&quot;:[]}"></div>`
	jobs, err := client.parseJobs(strings.NewReader(page), "")
	if err != nil || jobs == nil || len(jobs) != 0 {
		t.Errorf("empty jobs list: %v, %v", jobs, err)
	}
}
