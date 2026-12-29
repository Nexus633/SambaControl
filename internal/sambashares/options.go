package sambashares

import (
	"fmt"
	"strings"
)

// DefaultRecycleDir is the default subfolder name used by vfs_recycle.
const DefaultRecycleDir = ".recycle"

// DefaultRecycleExclude is the default pattern list excluded from vfs_recycle.
const DefaultRecycleExclude = "*.tmp|*.temp|~$*|*.part|*.crdownload"

// ShareOptions holds optional per-share convenience toggles.
type ShareOptions struct {
	Hidden             bool   `json:"hidden"`
	RecycleBin         bool   `json:"recycleBin"`
	RecycleDir         string `json:"recycleDir,omitempty"`
	RecycleExcludeTemp bool   `json:"recycleExcludeTemp"`
	HideRecycleDir     bool   `json:"hideRecycleDir"`
	MacOS              bool   `json:"macOS"`
	TimeMachine        bool   `json:"timeMachine"`
	ShowDotFiles       bool   `json:"showDotFiles"`
	BlockJunkFiles     bool   `json:"blockJunkFiles"`
	GuestOK            bool   `json:"guestOK"`
}

var managedVFSModules = map[string]bool{
	"catia":         true,
	"fruit":         true,
	"streams_xattr": true,
	"recycle":       true,
}

var managedJunkTokens = []string{
	".DS_Store",
	"Thumbs.db",
	"desktop.ini",
	".Spotlight-V100",
	".Trashes",
}

const appleDoubleToken = "._*"

// ValidateRecycleDir checks and normalizes a single folder name for vfs_recycle.
func ValidateRecycleDir(raw string) (string, error) {
	dir := strings.TrimSpace(raw)
	if dir == "" {
		return DefaultRecycleDir, nil
	}
	if len(dir) > 64 || dir == "." || dir == ".." || strings.HasSuffix(dir, ".") {
		return "", fmt.Errorf("Papierkorb-Ordnername ist ungültig")
	}
	if strings.ContainsAny(dir, "\r\n\x00/\\%;\"'*?<>|:") {
		return "", fmt.Errorf("Papierkorb-Ordnername ist ungültig")
	}
	return dir, nil
}

// NormalizeShareOptions enforces invariant rules on ShareOptions (Time Machine
// requires both macOS vfs_fruit support and a writable share, GuestOK requires
// a read-only share, and RecycleDir/sub-options require RecycleBin).
func NormalizeShareOptions(opts ShareOptions, readOnly bool) (ShareOptions, error) {
	if !opts.MacOS || readOnly {
		opts.TimeMachine = false
	}
	if !readOnly {
		opts.GuestOK = false
	}
	if opts.RecycleBin {
		dir, err := ValidateRecycleDir(opts.RecycleDir)
		if err != nil {
			return opts, err
		}
		opts.RecycleDir = dir
	} else {
		opts.RecycleDir = ""
		opts.RecycleExcludeTemp = false
		opts.HideRecycleDir = false
	}
	return opts, nil
}

func splitSlashList(raw string) []string {
	parts := strings.Split(raw, "/")
	tokens := make([]string, 0, len(parts))
	for _, part := range parts {
		token := strings.TrimSpace(part)
		if token != "" {
			tokens = append(tokens, token)
		}
	}
	return tokens
}

func formatSlashList(tokens []string) string {
	if len(tokens) == 0 {
		return ""
	}
	return "/" + strings.Join(tokens, "/") + "/"
}

func isManagedJunkToken(token string) bool {
	if strings.EqualFold(token, appleDoubleToken) {
		return true
	}
	for _, managed := range managedJunkTokens {
		if strings.EqualFold(token, managed) {
			return true
		}
	}
	return false
}

// MergeVetoFiles combines managed OS clutter veto patterns with any custom
// veto patterns already configured on the share. AppleDouble (._*) is only
// vetoed when macOS vfs_fruit is disabled.
func MergeVetoFiles(existing string, blockJunk, macOS bool) string {
	tokens := make([]string, 0)
	seen := make(map[string]bool)
	for _, token := range splitSlashList(existing) {
		lower := strings.ToLower(token)
		if isManagedJunkToken(token) || strings.EqualFold(token, "@@END@@") || seen[lower] {
			continue
		}
		seen[lower] = true
		tokens = append(tokens, token)
	}
	if blockJunk {
		for _, managed := range managedJunkTokens {
			lower := strings.ToLower(managed)
			if !seen[lower] {
				seen[lower] = true
				tokens = append(tokens, managed)
			}
		}
		if !macOS && !seen[strings.ToLower(appleDoubleToken)] {
			tokens = append(tokens, appleDoubleToken)
		}
	}
	return formatSlashList(tokens)
}

// MergeHideFiles updates the share's hide files list for the recycle folder
// while preserving any custom hide entries.
func MergeHideFiles(existing, previousRecycleDir, targetRecycleDir string, hideRecycle bool) string {
	prev := strings.TrimSpace(previousRecycleDir)
	if prev == "" {
		prev = DefaultRecycleDir
	}
	target := strings.TrimSpace(targetRecycleDir)
	if target == "" {
		target = DefaultRecycleDir
	}

	tokens := make([]string, 0)
	seen := make(map[string]bool)
	for _, token := range splitSlashList(existing) {
		lower := strings.ToLower(token)
		if strings.EqualFold(token, prev) || strings.EqualFold(token, target) || strings.EqualFold(token, "@@END@@") || seen[lower] {
			continue
		}
		seen[lower] = true
		tokens = append(tokens, token)
	}
	if hideRecycle && !seen[strings.ToLower(target)] {
		tokens = append(tokens, target)
	}
	return formatSlashList(tokens)
}

func hasManagedJunkVeto(raw string) bool {
	var hasDSStore, hasThumbs bool
	for _, token := range splitSlashList(raw) {
		if strings.EqualFold(token, ".DS_Store") {
			hasDSStore = true
		} else if strings.EqualFold(token, "Thumbs.db") {
			hasThumbs = true
		}
	}
	return hasDSStore && hasThumbs
}

func hasSlashToken(raw, target string) bool {
	target = strings.TrimSpace(target)
	if target == "" {
		return false
	}
	for _, token := range splitSlashList(raw) {
		if strings.EqualFold(token, target) {
			return true
		}
	}
	return false
}

// MergeVFSObjects combines managed Samba VFS modules (catia, fruit,
// streams_xattr, recycle) with any pre-existing custom modules on the share.
func MergeVFSObjects(existing string, recycle, macos bool) string {
	custom := make([]string, 0)
	seen := make(map[string]bool)
	for _, token := range strings.Fields(existing) {
		lower := strings.ToLower(token)
		if managedVFSModules[lower] || seen[lower] {
			continue
		}
		seen[lower] = true
		custom = append(custom, token)
	}

	modules := make([]string, 0, len(custom)+4)
	if macos {
		modules = append(modules, "catia", "fruit", "streams_xattr")
	}
	modules = append(modules, custom...)
	if recycle {
		modules = append(modules, "recycle")
	}
	return strings.Join(modules, " ")
}

func optionKeyUpdates(existingVFS, existingVeto, existingHide, existingRecycleDir string, opts ShareOptions) []keyUpdate {
	updates := make([]keyUpdate, 0, 24)
	if opts.Hidden {
		updates = append(updates, keyUpdate{key: "browseable", value: stringPtr("no")})
	} else {
		updates = append(updates, keyUpdate{key: "browseable"})
	}
	updates = append(updates, keyUpdate{key: "browsable"})

	mergedVFS := MergeVFSObjects(existingVFS, opts.RecycleBin, opts.MacOS)
	if mergedVFS != "" {
		updates = append(updates, keyUpdate{key: "vfs objects", value: stringPtr(mergedVFS)})
	} else {
		updates = append(updates, keyUpdate{key: "vfs objects"})
	}
	updates = append(updates, keyUpdate{key: "vfs object"})

	recycleDir := opts.RecycleDir
	if recycleDir == "" {
		recycleDir = DefaultRecycleDir
	}
	recycleKeys := []struct {
		key string
		val string
	}{
		{"recycle:repository", recycleDir},
		{"recycle:keeptree", "yes"},
		{"recycle:versions", "yes"},
		{"recycle:touch", "yes"},
		{"recycle:directory_mode", "0770"},
	}
	for _, item := range recycleKeys {
		if opts.RecycleBin {
			updates = append(updates, keyUpdate{key: item.key, value: stringPtr(item.val)})
		} else {
			updates = append(updates, keyUpdate{key: item.key})
		}
	}
	if opts.RecycleBin && opts.RecycleExcludeTemp {
		updates = append(updates, keyUpdate{key: "recycle:exclude", value: stringPtr(DefaultRecycleExclude)})
	} else {
		updates = append(updates, keyUpdate{key: "recycle:exclude"})
	}

	mergedHide := MergeHideFiles(existingHide, existingRecycleDir, recycleDir, opts.RecycleBin && opts.HideRecycleDir)
	if mergedHide != "" {
		updates = append(updates, keyUpdate{key: "hide files", value: stringPtr(mergedHide)})
	} else {
		updates = append(updates, keyUpdate{key: "hide files"})
	}

	if opts.ShowDotFiles {
		updates = append(updates, keyUpdate{key: "hide dot files", value: stringPtr("no")})
	} else {
		updates = append(updates, keyUpdate{key: "hide dot files"})
	}

	mergedVeto := MergeVetoFiles(existingVeto, opts.BlockJunkFiles, opts.MacOS)
	if mergedVeto != "" {
		updates = append(updates, keyUpdate{key: "veto files", value: stringPtr(mergedVeto)})
	} else {
		updates = append(updates, keyUpdate{key: "veto files"})
	}
	if opts.BlockJunkFiles {
		updates = append(updates, keyUpdate{key: "delete veto files", value: stringPtr("yes")})
	} else if mergedVeto == "" {
		updates = append(updates, keyUpdate{key: "delete veto files"})
	}

	fruitKeys := []struct {
		key string
		val string
	}{
		{"fruit:metadata", "stream"},
		{"fruit:model", "MacSamba"},
		{"fruit:posix_rename", "yes"},
		{"fruit:veto_appledouble", "no"},
		{"fruit:wipe_intentionally_left_blank_rfork", "yes"},
		{"fruit:delete_empty_adfiles", "yes"},
	}
	for _, item := range fruitKeys {
		if opts.MacOS {
			updates = append(updates, keyUpdate{key: item.key, value: stringPtr(item.val)})
		} else {
			updates = append(updates, keyUpdate{key: item.key})
		}
	}

	if opts.MacOS && opts.TimeMachine {
		updates = append(updates, keyUpdate{key: "fruit:time machine", value: stringPtr("yes")})
	} else {
		updates = append(updates, keyUpdate{key: "fruit:time machine"})
	}

	if opts.GuestOK {
		updates = append(updates, keyUpdate{key: "guest ok", value: stringPtr("yes")})
		updates = append(updates, keyUpdate{key: "public"})
	} else {
		updates = append(updates, keyUpdate{key: "guest ok"})
		updates = append(updates, keyUpdate{key: "public"})
	}

	return updates
}

func appendShareOptionLines(builder *strings.Builder, opts ShareOptions) {
	for _, update := range optionKeyUpdates("", "", "", "", opts) {
		if update.value != nil {
			fmt.Fprintf(builder, "\t%s = %s\n", update.key, *update.value)
		}
	}
}
