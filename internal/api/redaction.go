package api

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/CarterPerez-dev/hive/pkg/types"
)

var sensitiveFieldNames = map[string]struct{}{
	"password": {}, "passwd": {}, "pass": {}, "secret": {},
	"token": {}, "authorization": {}, "proxy-authorization": {},
}

var secretAssignment = regexp.MustCompile(`(?i)\b(password|passwd|pass|secret|token|authorization|proxy-authorization)(\s*[:=]\s*)(?:"[^"]*"|'[^']*'|[^&;,\r\n]+)`)
var ftpPassword = regexp.MustCompile(`(?i)\bPASS\s+[^\s\r\n]+`)
var curlCredentials = regexp.MustCompile(`(?i)(\s-u\s+)(?:"[^"]*"|'[^']*'|[^\s]+)`)

func redactServiceData(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return raw
	}
	var data interface{}
	if err := json.Unmarshal(raw, &data); err != nil {
		return json.RawMessage(`{"redacted":true}`)
	}
	data = redactValue(data)
	clean, err := json.Marshal(data)
	if err != nil {
		return json.RawMessage(`{"redacted":true}`)
	}
	return clean
}

func redactValue(value interface{}) interface{} {
	switch data := value.(type) {
	case map[string]interface{}:
		for key, item := range data {
			if _, sensitive := sensitiveFieldNames[strings.ToLower(strings.TrimSpace(key))]; sensitive {
				data[key] = "[REDACTED]"
				continue
			}
			data[key] = redactValue(item)
		}
		return data
	case []interface{}:
		for i, item := range data {
			data[i] = redactValue(item)
		}
		return data
	case string:
		data = secretAssignment.ReplaceAllString(data, "$1$2[REDACTED]")
		data = ftpPassword.ReplaceAllString(data, "PASS [REDACTED]")
		data = curlCredentials.ReplaceAllString(data, "$1[REDACTED]")
		return data
	}
	return value
}

func redactEvent(ev *types.Event) *types.Event {
	if ev == nil {
		return nil
	}
	copy := *ev
	copy.ServiceData = redactServiceData(ev.ServiceData)
	return &copy
}

func redactEvents(events []*types.Event) []*types.Event {
	clean := make([]*types.Event, 0, len(events))
	for _, ev := range events {
		clean = append(clean, redactEvent(ev))
	}
	return clean
}
