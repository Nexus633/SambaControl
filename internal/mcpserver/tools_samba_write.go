package mcpserver

import (
	"context"
	"encoding/json"
	"strings"

	"SambaClient/internal/sambashares"
)

const oneTimePasswordNotice = "Store this one-time password securely and change it after first use. It is never logged or persisted by Samba Control."

func (s *Server) toolCreateDirectory(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
		Path      string `json:"path"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	err := s.app.CreateSambaDirectory(id, args.Path)
	return map[string]any{"created": err == nil, "path": args.Path}, id, err
}

func (s *Server) toolUpdateSambaUserDescription(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID   string `json:"profileId"`
		Username    string `json:"username"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	err := s.app.UpdateSambaUserDescription(id, args.Username, args.Description)
	return map[string]any{"updated": err == nil, "username": args.Username}, id, err
}

func (s *Server) toolCreateSambaGroup(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID   string `json:"profileId"`
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	err := s.app.CreateSambaGroup(id, args.Name, args.Description)
	return map[string]any{"created": err == nil, "name": args.Name}, id, err
}

func (s *Server) toolAddSambaGroupMember(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
		Group     string `json:"group"`
		Username  string `json:"username"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	err := s.app.AddSambaGroupMember(id, args.Group, args.Username)
	return map[string]any{"added": err == nil, "group": args.Group, "username": args.Username}, id, err
}

func (s *Server) toolRemoveSambaGroupMember(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
		Group     string `json:"group"`
		Username  string `json:"username"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	err := s.app.RemoveSambaGroupMember(id, args.Group, args.Username)
	return map[string]any{"removed": err == nil, "group": args.Group, "username": args.Username}, id, err
}

func (s *Server) toolUpdateSambaGroupDescription(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID   string `json:"profileId"`
		Group       string `json:"group"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	err := s.app.UpdateSambaGroupDescription(id, args.Group, args.Description)
	return map[string]any{"updated": err == nil, "group": args.Group}, id, err
}

func (s *Server) toolPrepareServer(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	res, err := s.app.PrepareServer(id)
	return res, id, err
}

func (s *Server) toolAllowSambaFirewall(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	res, err := s.app.AllowSambaFirewall(id)
	return res, id, err
}

func (s *Server) toolRemoveSambaFirewall(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	res, err := s.app.RemoveSambaFirewall(id)
	return res, id, err
}

func (s *Server) toolApplyShareSELinuxContext(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
		Path      string `json:"path"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	err := s.app.ApplyShareSELinuxContext(id, args.Path)
	return map[string]any{"applied": err == nil, "path": args.Path}, id, err
}

func (s *Server) toolSaveSambaConfig(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
		Content   string `json:"content"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	err := s.app.SaveSambaConfig(id, args.Content)
	return map[string]any{"saved": err == nil}, id, err
}

type shareMutationArgs struct {
	ProfileID  string                   `json:"profileId"`
	Name       string                   `json:"name"`
	Path       string                   `json:"path"`
	Comment    string                   `json:"comment"`
	ReadOnly   bool                     `json:"readOnly"`
	ValidUsers string                   `json:"validUsers"`
	Options    sambashares.ShareOptions `json:"options"`
}

func (s *Server) toolCreateShare(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args shareMutationArgs
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	err := s.app.CreateSambaShare(id, args.Name, args.Path, args.Comment, args.ReadOnly, args.ValidUsers, args.Options)
	return map[string]any{"created": err == nil, "name": args.Name, "path": args.Path}, id, err
}

func (s *Server) toolUpdateShare(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args shareMutationArgs
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	err := s.app.UpdateSambaShare(id, args.Name, args.Path, args.Comment, args.ReadOnly, args.ValidUsers, args.Options)
	return map[string]any{"updated": err == nil, "name": args.Name, "path": args.Path}, id, err
}

func (s *Server) toolDeleteShare(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
		Name      string `json:"name"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	err := s.app.DeleteSambaShare(id, args.Name)
	return map[string]any{"deleted": err == nil, "name": args.Name}, id, err
}

func (s *Server) toolCreateSambaUser(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID   string `json:"profileId"`
		Username    string `json:"username"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	pw, err := GenerateOneTimePassword(24)
	if err != nil {
		return nil, id, err
	}
	if err := s.app.CreateSambaUser(id, args.Username, pw, args.Description); err != nil {
		return nil, id, err
	}
	return map[string]any{
		"created":         true,
		"username":        args.Username,
		"oneTimePassword": pw,
		"warning":         oneTimePasswordNotice,
	}, id, nil
}

func (s *Server) toolResetSambaUserPassword(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
		Username  string `json:"username"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	pw, err := GenerateOneTimePassword(24)
	if err != nil {
		return nil, id, err
	}
	if err := s.app.ChangeSambaUserPassword(id, args.Username, pw); err != nil {
		return nil, id, err
	}
	return map[string]any{
		"updated":         true,
		"username":        args.Username,
		"oneTimePassword": pw,
		"warning":         oneTimePasswordNotice,
	}, id, nil
}

func (s *Server) toolDeleteSambaUser(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
		Username  string `json:"username"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	err := s.app.DeleteSambaUser(id, args.Username)
	return map[string]any{"deleted": err == nil, "username": args.Username}, id, err
}

func (s *Server) toolDeleteSambaGroup(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string `json:"profileId"`
		Group     string `json:"group"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	err := s.app.DeleteSambaGroup(id, args.Group)
	return map[string]any{"deleted": err == nil, "group": args.Group}, id, err
}

func (s *Server) toolRestoreSambaBackupSnapshot(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string   `json:"profileId"`
		FileNames []string `json:"fileNames"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	res, err := s.app.RestoreSambaBackupSnapshot(id, args.FileNames)
	return map[string]any{"restored": res}, id, err
}

func (s *Server) toolDeleteSambaBackups(_ context.Context, raw json.RawMessage) (any, string, error) {
	var args struct {
		ProfileID string   `json:"profileId"`
		FileNames []string `json:"fileNames"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return nil, "", err
	}
	id := strings.TrimSpace(args.ProfileID)
	err := s.app.DeleteSambaBackups(id, args.FileNames)
	return map[string]any{"deleted": err == nil, "count": len(args.FileNames)}, id, err
}
