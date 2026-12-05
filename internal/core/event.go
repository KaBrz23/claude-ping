package core

import (
	"encoding/json"
	"strings"
)

// Event é o JSON que o Claude Code manda no stdin de cada hook, já normalizado.
type Event struct {
	Name       string // hook_event_name
	SID        string
	CWD        string
	Transcript string
	Type       string // tipo de aviso ("" = não gera aviso)

	Message     string // message do Notification/Elicitation
	NotifType   string
	Snippet     string // last_assistant_message (Stop)
	ErrorKind   string // StopFailure.error
	ErrorDetail string
	AgentType   string
	TaskSubject string
	ToolName    string
	Server      string
	Trigger     string
	Reason      string

	// subagentes em segundo plano ainda rodando segundo o payload (Stop/SubagentStop)
	BgSubagents int
}

type rawEvent struct {
	Name        string `json:"hook_event_name"`
	SessionID   string `json:"session_id"`
	CWD         string `json:"cwd"`
	Transcript  string `json:"transcript_path"`
	Message     string `json:"message"`
	NotifType   string `json:"notification_type"`
	LastMsg     string `json:"last_assistant_message"`
	Error       string `json:"error"`
	ErrorDetail string `json:"error_details"`
	AgentType   string `json:"agent_type"`
	TaskSubject string `json:"task_subject"`
	Subject     string `json:"subject"`
	ToolName    string `json:"tool_name"`
	McpServer   string `json:"mcp_server_name"`
	Server      string `json:"server_name"`
	Trigger     string `json:"trigger"`
	Reason      string `json:"reason"`
	Bg          []struct {
		Type   string `json:"type"`
		Status string `json:"status"`
	} `json:"background_tasks"`
}

// ParseEvent lê o JSON do hook. Erro de JSON = evento ignorado (falha em silêncio).
func ParseEvent(b []byte) (Event, bool) {
	var r rawEvent
	if err := json.Unmarshal(b, &r); err != nil || r.Name == "" {
		return Event{}, false
	}
	e := Event{
		Name: r.Name, SID: cleanSID(r.SessionID), CWD: r.CWD, Transcript: r.Transcript,
		Message: r.Message, NotifType: r.NotifType, Snippet: r.LastMsg,
		ErrorKind: r.Error, ErrorDetail: r.ErrorDetail, AgentType: r.AgentType,
		ToolName: r.ToolName, Trigger: r.Trigger, Reason: r.Reason,
	}
	if e.SID == "" {
		e.SID = "sessao"
	}
	e.TaskSubject = r.TaskSubject
	if e.TaskSubject == "" {
		e.TaskSubject = r.Subject
	}
	e.Server = r.McpServer
	if e.Server == "" {
		e.Server = r.Server
	}
	for _, t := range r.Bg {
		if t.Type == "subagent" && (t.Status == "" || t.Status == "running" || t.Status == "pending") {
			e.BgSubagents++
		}
	}
	e.Type = classify(&e)
	return e, true
}

func cleanSID(s string) string {
	var b strings.Builder
	for _, c := range s {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' {
			b.WriteRune(c)
		}
		if b.Len() >= 48 {
			break
		}
	}
	return b.String()
}

func classify(e *Event) string {
	switch e.Name {
	case "Stop":
		return TStop
	case "StopFailure":
		return TError
	case "Notification":
		switch e.NotifType {
		case "permission_prompt":
			return TPermission
		case "idle_prompt":
			return TIdle
		case "elicitation_dialog", "elicitation_url_dialog":
			return TElicitation
		case "auth_success", "auth_storage_failure", "elicitation_complete", "elicitation_response":
			return ""
		case "":
			if strings.Contains(strings.ToLower(e.Message), "permission") {
				return TPermission
			}
			return TIdle
		default:
			return TIdle
		}
	case "SubagentStop":
		// agent_type vazio = subagente interno do Claude Code (roda depois de cada
		// resposta, sem Task/Agent do usuário): só conta no estado, nunca avisa.
		if strings.TrimSpace(e.AgentType) == "" {
			return ""
		}
		return TSubagent
	case "TaskCompleted":
		return TTask
	case "PermissionDenied":
		return TDenied
	case "Elicitation":
		return TElicitation
	case "PreCompact":
		return TCompact
	}
	return ""
}

// StateEvents são eventos que só mexem no estado (não avisam).
func (e *Event) StateOnly() bool {
	switch e.Name {
	case "UserPromptSubmit", "SubagentStart", "SessionEnd", "SessionStart":
		return true
	}
	return false
}
