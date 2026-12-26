package sambashares

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

// readManagedIncludes returns the generated manifest and whether it exists.
func readManagedIncludes(ctx context.Context, runner EditorRunner) (string, bool, error) {
	if _, err := runner.Execute(ctx, "test -e "+shellQuote(ManagedIncludesPath), ""); err != nil {
		return "", false, nil
	}
	out, err := runner.Execute(ctx, "cat "+shellQuote(ManagedIncludesPath), "")
	if err != nil {
		return "", false, nil
	}
	return out, true, nil
}

// managedIncludesFor renders the manifest for the final drop-in set. addPath
// and removePath describe the share change being applied; main-only shares are
// not drop-ins and stay in smb.conf.
func managedIncludesFor(setup *shareSetup, addPath, addContent, removePath string) string {
	dropIns := make(map[string]string, len(setup.dropIns)+1)
	for path, content := range setup.dropIns {
		dropIns[path] = content
	}
	if removePath != "" {
		delete(dropIns, removePath)
	}
	if addPath != "" {
		dropIns[addPath] = addContent
	}
	return renderManagedIncludes(dropIns)
}

// renderManagedIncludes writes one include line per share drop-in. The
// manifest itself and non-.conf files (for example gdbcommands) are skipped.
func renderManagedIncludes(dropIns map[string]string) string {
	paths := make([]string, 0, len(dropIns))
	for path := range dropIns {
		if path == ManagedIncludesPath || path == GlobalConfigPath {
			continue
		}
		if !strings.HasSuffix(path, ".conf") {
			continue
		}
		paths = append(paths, path)
	}
	sort.Strings(paths)

	var builder strings.Builder
	builder.WriteString("# Managed by Samba Control: share drop-ins\n")
	builder.WriteString("# Generated file. Do not edit; Samba Control regenerates this file.\n")
	for _, path := range paths {
		fmt.Fprintf(&builder, "include = %s\n", path)
	}
	return builder.String()
}
