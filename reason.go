package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

var urlQuery = regexp.MustCompile(`\?[^\s"']*`)

// markdown control characters would make Telegram reject the whole message
var markdownChars = strings.NewReplacer("_", "-", "*", "", "`", "", "[", "(")

// failureReason says why a check failed: the "failing" list of a readiness
// response when there is one, otherwise the first probe error.
func failureReason(res *Result) string {
	reason := ""
	var body struct {
		Data struct {
			Failing    []string `json:"failing"`
			DiskFreeMB *int     `json:"disk_free_mb"`
		} `json:"data"`
	}
	if json.Unmarshal([]byte(res.Body), &body) == nil && len(body.Data.Failing) > 0 {
		reason = strings.Join(body.Data.Failing, ", ")
		if body.Data.DiskFreeMB != nil && strings.Contains(reason, "disk") {
			reason += fmt.Sprintf(" (%d MB free)", *body.Data.DiskFreeMB)
		}
	} else if len(res.Errors) > 0 {
		reason = urlQuery.ReplaceAllString(res.Errors[0], "")
	}
	return markdownChars.Replace(reason)
}
