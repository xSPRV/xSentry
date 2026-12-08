package reporter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/Dokuqui/xSentry/internal/console"
	"github.com/Dokuqui/xSentry/internal/scanner"
)

func ReportFindings(findings []scanner.Finding, reportUrl, format string, output io.Writer) error {
	var err error
	switch format {
	case "text":
		printToConsole(findings)
	case "json":
		err = writeJSON(output, findings)
	case "sarif":
		err = writeSARIF(output, findings)
	default:
		return fmt.Errorf("unsupported report format %q", format)
	}
	if err != nil {
		return fmt.Errorf("failed to write %s report: %w", format, err)
	}

	if reportUrl != "" && len(findings) > 0 {
		console.Progress("Sending findings report")
		if err := sendToURL(findings, reportUrl); err != nil {
			return fmt.Errorf("failed to send JSON report: %w", err)
		}
		console.Success("Findings report sent")
	}
	return nil
}

func writeJSON(output io.Writer, findings []scanner.Finding) error {
	type finding struct {
		scanner.Finding
		RuleID string `json:"rule_id"`
	}
	report := struct {
		SchemaVersion int       `json:"schema_version"`
		Count         int       `json:"count"`
		Findings      []finding `json:"findings"`
	}{
		SchemaVersion: 1,
		Count:         len(findings),
		Findings:      make([]finding, 0, len(findings)),
	}
	for _, result := range findings {
		report.Findings = append(report.Findings, finding{Finding: result, RuleID: result.RuleID})
	}
	return json.NewEncoder(output).Encode(report)
}

func printToConsole(findings []scanner.Finding) {
	if len(findings) == 0 {
		return
	}

	console.Warning(fmt.Sprintf("%d potential secret finding(s)", len(findings)))
	for _, f := range findings {
		console.Error("Potential secret")
		console.Detail("File", f.File)
		console.Detail("Line", fmt.Sprint(f.Line))
		console.Detail("Rule", f.Details)
		if f.Commit != "" {
			console.Detail("Commit", f.Commit)
		}
	}
}

func sendToURL(findings []scanner.Finding, url string) error {
	payload := struct {
		Findings []scanner.Finding `json:"findings"`
		Count    int               `json:"count"`
	}{
		Findings: findings,
		Count:    len(findings),
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("server returned non-2xx status: %s", resp.Status)
	}

	return nil
}
