package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

type DiscordHook struct {
	CriticalWebhookURL string
	ErrorWebhookURL    string
	WarningWebhookURL  string
	AppEnv             string
	LogChan            chan *logrus.Entry
	lastNotified       sync.Map
}

type DiscordPayload struct {
	Content string  `json:"content"`
	Embeds  []Embed `json:"embeds"`
}

type Embed struct {
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Color       int          `json:"color"`
	Fields      []EmbedField `json:"fields"`
	Timestamp   string       `json:"timestamp"`
}

type EmbedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline"`
}

func NewDiscordHook(criticalURL, errorURL, warningURL, appEnv string) *DiscordHook {
	hook := &DiscordHook{
		CriticalWebhookURL: criticalURL,
		ErrorWebhookURL:    errorURL,
		WarningWebhookURL:  warningURL,
		AppEnv:             appEnv,
		LogChan:            make(chan *logrus.Entry, 100),
	}

	go hook.processLogs()

	return hook
}

func (h *DiscordHook) Levels() []logrus.Level {
	return []logrus.Level{
		logrus.PanicLevel,
		logrus.FatalLevel,
		logrus.ErrorLevel,
		logrus.WarnLevel,
	}
}

func (h *DiscordHook) Fire(entry *logrus.Entry) error {
	if h.AppEnv != "DOCKER" {
		return nil
	}

	if h.CriticalWebhookURL == "" && h.ErrorWebhookURL == "" && h.WarningWebhookURL == "" {
		return nil
	}

	// Create a copy of the entry to avoid race conditions
	fields := make(logrus.Fields)
	for k, v := range entry.Data {
		fields[k] = v
	}

	newEntry := &logrus.Entry{
		Logger:  entry.Logger,
		Data:    fields,
		Time:    entry.Time,
		Level:   entry.Level,
		Message: entry.Message,
	}

	// For Critical, Fatal, Panic: Send Synchronously to ensure it goes out before exit
	isCritical := entry.Level == logrus.PanicLevel || entry.Level == logrus.FatalLevel
	if val, ok := entry.Data["is_critical"].(bool); ok && val {
		isCritical = true
	}

	if isCritical {
		h.sendToDiscord(newEntry)
		return nil
	}

	// For Error, Warn: Send Asynchronously via channel
	select {
	case h.LogChan <- newEntry:
	default:
		// Drop log if channel is full to prevent blocking
	}

	return nil
}

func (h *DiscordHook) processLogs() {
	for entry := range h.LogChan {
		h.sendToDiscord(entry)
	}
}

func (h *DiscordHook) sendToDiscord(entry *logrus.Entry) {
	isCritical := entry.Level == logrus.PanicLevel || entry.Level == logrus.FatalLevel
	if val, ok := entry.Data["is_critical"].(bool); ok && val {
		isCritical = true
	}

	// Throttling Logic for Automated Tool Warnings
	if isAutomated, ok := entry.Data["is_automated_tool"].(bool); ok && isAutomated {
		identifier := fmt.Sprintf("%v", entry.Data["ip"])
		if user, ok := entry.Data["username"]; ok {
			identifier = fmt.Sprintf("%v", user)
		}

		throttleKey := "automated_" + identifier
		if lastTime, ok := h.lastNotified.Load(throttleKey); ok {
			if time.Since(lastTime.(time.Time)) < 1*time.Minute {
				return // Skip Discord notification, already notified recently
			}
		}
		h.lastNotified.Store(throttleKey, time.Now())
	}

	webhookURL := h.ErrorWebhookURL
	title := "Error Log"

	if isCritical {
		webhookURL = h.CriticalWebhookURL
		title = "CRITICAL LOG"
	} else if entry.Level == logrus.WarnLevel {
		webhookURL = h.WarningWebhookURL
		title = "Warning Log"
	}

	if webhookURL == "" {
		return
	}

	// User requested format:
	// Automated tool detected
	// Time: ...
	// Log: ...
	// IP: ...
	// UA: ...

	var b strings.Builder

	// Specific handling for automated tools to match user request exactly
	if isAutomated, ok := entry.Data["is_automated_tool"].(bool); ok && isAutomated {
		b.WriteString(entry.Message + "\n\n") // "Automated tool detected"
	} else {
		// Standard log header
		emoji := "⚠️"
		if isCritical {
			emoji = "🚨"
		} else if entry.Level == logrus.ErrorLevel {
			emoji = "❌"
		}
		b.WriteString(fmt.Sprintf("%s **%s**\n\n", emoji, title))
		b.WriteString(fmt.Sprintf("**Log**: %s\n", entry.Message))
	}

	b.WriteString(fmt.Sprintf("**Time**: %s\n", entry.Time.Format("Mon, 02 Jan 2006 15:04:05 MST")))

	// Helper to safely get string from data
	getString := func(key string) string {
		if v, ok := entry.Data[key]; ok {
			return fmt.Sprintf("%v", v)
		}
		return ""
	}

	ip := getString("ip")
	if ip != "" {
		b.WriteString(fmt.Sprintf("**IP**: `%s`\n", ip))
	}

	ua := getString("user_agent")
	if ua == "" {
		ua = getString("detected_ua")
	}
	if ua != "" {
		b.WriteString(fmt.Sprintf("**UA**: `%s`\n", ua))
	}

	// Add other context fields
	excludedKeys := map[string]bool{
		"ip": true, "user_agent": true, "detected_ua": true,
		"is_critical": true, "is_automated_tool": true,
		"time": true, "username": true, // username often duplicate or handled elsewhere
	}

	// Add username if available
	if user := getString("username"); user != "" {
		b.WriteString(fmt.Sprintf("**User**: `%s`\n", user))
	}

	for k, v := range entry.Data {
		if excludedKeys[k] {
			continue
		}
		b.WriteString(fmt.Sprintf("**%s**: `%v`\n", k, v))
	}

	b.WriteString("\n------------------------------------------------\n")

	payload := DiscordPayload{
		Content: b.String(),
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Post(webhookURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return
	}
	defer resp.Body.Close()
}

func shortenUserAgent(ua string) string {
	if ua == "" {
		return "Unknown"
	}

	if len(ua) > 20 {
		// Try to find common tools/browsers
		common := []string{"Postman", "curl", "Mozilla", "Chrome", "Safari", "Firefox", "python-requests"}
		for _, tool := range common {
			// Simple contains check (case insensitive ideally, but exact for now)
			if len(ua) >= len(tool) && ua[:len(tool)] == tool {
				return tool
			}
		}
		// If automated tool detected logic populated it, it might be granular.
		// Fallback: First 20 chars
		return ua[:20] + "..."
	}
	return ua
}

func Critical(args ...interface{}) {
	Logger.WithField("is_critical", true).Error(args...)
}

func Criticalf(format string, args ...interface{}) {
	Logger.WithField("is_critical", true).Errorf(format, args...)
}
