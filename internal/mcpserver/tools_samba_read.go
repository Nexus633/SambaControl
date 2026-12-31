package mcpserver

import (
	"context"
	"encoding/json"
	"strings"
)

func (s *Server) toolProbeServer(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	res, err := s.app.ProbeServer(id)
	if err == nil && strings.EqualFold(strings.TrimSpace(res.PrivilegeMode), "root") {
		hasWarn := false
		for _, w := range res.Warnings {
			if w == directRootSecurityWarning {
				hasWarn = true
				break
			}
		}
		if !hasWarn {
			res.Warnings = append(res.Warnings, directRootSecurityWarning)
		}
	}
	return res, id, err
}

func (s *Server) toolListShares(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	res, err := s.app.ListShares(id)
	return map[string]any{"shares": res}, id, err
}

func (s *Server) toolListDirectories(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
		Path      string `json:"path"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	res, err := s.app.ListSambaDirectories(id, args.Path)
	return map[string]any{"directories": res}, id, err
}

func (s *Server) toolCheckDirectoryAccess(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID  string `json:"profileId"`
		Path       string `json:"path"`
		ValidUsers string `json:"validUsers"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	res, err := s.app.CheckDirectoryAccess(id, args.Path, args.ValidUsers)
	return map[string]any{"issues": res}, id, err
}

func (s *Server) toolListSambaUsers(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	res, err := s.app.ListSambaUsers(id)
	return map[string]any{"users": res}, id, err
}

func (s *Server) toolListSambaGroups(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	res, err := s.app.ListSambaGroups(id)
	return map[string]any{"groups": res}, id, err
}

func (s *Server) toolGetSambaConfig(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	cfg, err := s.app.GetSambaConfig(id)
	return map[string]any{"content": cfg}, id, err
}

func (s *Server) toolGetSambaConnections(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	res, err := s.app.GetSambaConnections(id)
	return map[string]any{"connections": res}, id, err
}

func (s *Server) toolGetSambaLogs(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID  string `json:"profileId"`
		Lines      int    `json:"lines"`
		Source     string `json:"source"`
		ClientFile string `json:"clientFile"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	if args.Lines <= 0 {
		args.Lines = 200
	}
	res, err := s.app.GetSambaLogsFromSource(id, args.Lines, args.Source, args.ClientFile)
	return res, id, err
}

func (s *Server) toolListSambaBackups(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	res, err := s.app.ListSambaBackups(id)
	return map[string]any{"backups": res}, id, err
}

func (s *Server) toolPreviewSambaBackup(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
		FileName  string `json:"fileName"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	res, err := s.app.PreviewSambaBackup(id, args.FileName)
	return res, id, err
}
