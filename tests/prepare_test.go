package tests

import (
	"context"
	"errors"
	"strings"
	"testing"

	"SambaClient/internal/appcore"
)

type fakePrepareRunner struct {
	installed          bool
	serviceActive      bool
	autoStartOnInstall bool
	files              map[string]string
	commands           []string
}

func (r *fakePrepareRunner) Output(ctx context.Context, command string) (string, error) {
	return r.Execute(ctx, command, "")
}

func (r *fakePrepareRunner) Execute(_ context.Context, command, stdin string) (string, error) {
	r.commands = append(r.commands, command)
	if r.files == nil {
		r.files = map[string]string{"/etc/samba/smb.conf": "[global]\n   workgroup = WORKGROUP\n"}
	}

	switch {
	case command == "cat /etc/os-release":
		return "NAME=\"Debian GNU/Linux\"\nID=debian\nVERSION_ID=\"13\"\nID_LIKE=debian", nil
	case command == "cat /proc/1/comm":
		return "systemd", nil
	case command == "command -v apt-get":
		return "/usr/bin/apt-get", nil
	case command == "apt-get update":
		return "", nil
	case strings.HasPrefix(command, "DEBIAN_FRONTEND=noninteractive apt-get install -y "):
		r.installed = true
		if r.autoStartOnInstall {
			r.serviceActive = true
		}
		return "", nil
	case command == "systemctl list-unit-files smbd.service --no-legend":
		if r.installed {
			return "smbd.service enabled", nil
		}
		return "", errors.New("unit not found")
	case command == "systemctl is-active --quiet smbd.service":
		if r.serviceActive {
			return "", nil
		}
		return "", errors.New("inactive")
	case command == "systemctl enable --now smbd":
		r.serviceActive = true
		return "", nil
	case strings.HasPrefix(command, "command -v "):
		bin := strings.TrimPrefix(command, "command -v ")
		switch bin {
		case "getent", "id", "groupadd", "useradd", "usermod", "gpasswd", "groupdel", "find":
			return "/usr/bin/" + bin, nil
		case "smbd", "nmbd", "smbcontrol", "smbstatus", "pdbedit", "smbpasswd", "testparm", "setfacl", "getfacl":
			if r.installed {
				return "/usr/sbin/" + bin, nil
			}
			return "", errors.New("missing")
		default:
			return "", errors.New("missing")
		}
	case command == "smbd -V":
		if r.installed {
			return "Version 4.22.11-Debian", nil
		}
		return "", errors.New("missing")
	case strings.Contains(command, "setfacl -m u:nobody:rwx"):
		if r.installed {
			return "", nil
		}
		return "", errors.New("missing")
	case command == "testparm -s --parameter-name='config file'":
		if r.installed {
			return "Load smb config files from /etc/samba/smb.conf\n", nil
		}
		return "", errors.New("missing")
	case command == "testparm -s >/dev/null 2>&1" || strings.HasPrefix(command, "testparm -s "):
		if r.installed {
			return "", nil
		}
		return "", errors.New("missing")
	case strings.HasPrefix(command, "test -d /etc/samba/smb.d &&"):
		if r.files["/etc/samba/smb.d/00-global.conf"] != "" && r.files["/etc/samba/smb.d/managed-includes.conf"] != "" {
			return "", nil
		}
		return "", errors.New("missing layout")
	case command == "id -un":
		return "root", nil
	case command == "id -u":
		return "0", nil
	case strings.HasPrefix(command, "mkdir -p ") || strings.HasPrefix(command, "chmod ") || strings.HasPrefix(command, "find "):
		return "", nil
	case strings.HasPrefix(command, "test -e "):
		path := strings.Trim(strings.TrimPrefix(command, "test -e "), "'")
		if _, ok := r.files[path]; ok {
			return "", nil
		}
		return "", errors.New("missing")
	case strings.HasPrefix(command, "install -m 0600 "):
		return "", nil
	case strings.HasPrefix(command, "cat > "):
		target := strings.Trim(strings.TrimPrefix(command, "cat > "), "'")
		if idx := strings.Index(target, ".tmp-"); idx > 0 {
			target = target[:idx]
		}
		r.files[target] = stdin
		return "", nil
	case strings.HasPrefix(command, "mv "):
		parts := strings.Fields(command)
		if len(parts) >= 3 {
			src := strings.Trim(parts[1], "'")
			dst := strings.Trim(parts[2], "'")
			if idx := strings.Index(src, ".tmp-"); idx > 0 {
				src = src[:idx]
			}
			r.files[dst] = r.files[src]
		}
		return "", nil
	case strings.HasPrefix(command, "/bin/cat "):
		path := strings.Trim(strings.TrimPrefix(command, "/bin/cat "), "'")
		return r.files[path], nil
	case strings.Contains(command, "@@FILE@@"):
		return "", nil
	case command == "smbcontrol all reload-config":
		if !r.serviceActive {
			return "", errors.New("smbd not running")
		}
		return "", nil
	}
	return "", errors.New("unexpected command: " + command)
}

func TestPrepareHostStartsNewlyInstalledServicesBeforeDropInSetup(t *testing.T) {
	runner := &fakePrepareRunner{}
	var events []appcore.PrepareStepEvent
	facts, err := appcore.PrepareHost(context.Background(), runner, 30, "p1", nil, func(event appcore.PrepareStepEvent) {
		events = append(events, event)
	})
	if err != nil {
		t.Fatalf("PrepareHost() error = %v", err)
	}
	if !facts.Ready || !facts.ConfigPrepared {
		t.Fatalf("facts = %+v, want Ready=true and ConfigPrepared=true", facts)
	}
	installIdx, serviceIdx, reloadIdx := -1, -1, -1
	for i, cmd := range runner.commands {
		if strings.Contains(cmd, "apt-get install -y") && installIdx == -1 {
			installIdx = i
		}
		if cmd == "systemctl enable --now smbd" && serviceIdx == -1 {
			serviceIdx = i
		}
		if cmd == "smbcontrol all reload-config" && reloadIdx == -1 {
			reloadIdx = i
		}
	}
	if installIdx == -1 || serviceIdx == -1 || reloadIdx == -1 {
		t.Fatalf("missing expected steps: install=%d service=%d reload=%d", installIdx, serviceIdx, reloadIdx)
	}
	if !(installIdx < serviceIdx && serviceIdx < reloadIdx) {
		t.Fatalf("wrong order: install=%d service=%d reload=%d", installIdx, serviceIdx, reloadIdx)
	}

	finalStatus := make(map[string]string)
	for _, ev := range events {
		finalStatus[ev.StepID] = ev.Status
	}
	for _, stepID := range []string{"probe", "packages", "services", "config", "verify"} {
		if finalStatus[stepID] != "done" {
			t.Fatalf("step %s final status = %q, want done (events=%+v)", stepID, finalStatus[stepID], events)
		}
	}
}

func TestPrepareHostMarksAlreadyActiveServicesAsDone(t *testing.T) {
	runner := &fakePrepareRunner{autoStartOnInstall: true}
	var events []appcore.PrepareStepEvent
	facts, err := appcore.PrepareHost(context.Background(), runner, 30, "p1", nil, func(event appcore.PrepareStepEvent) {
		events = append(events, event)
	})
	if err != nil {
		t.Fatalf("PrepareHost() error = %v", err)
	}
	if !facts.Ready {
		t.Fatalf("facts.Ready = false, want true")
	}
	for _, cmd := range runner.commands {
		if strings.HasPrefix(cmd, "systemctl enable --now") {
			t.Fatalf("unexpected service start command %q when service is already active", cmd)
		}
	}
	var lastServices appcore.PrepareStepEvent
	for _, ev := range events {
		if ev.StepID == "services" {
			lastServices = ev
		}
	}
	if lastServices.Status != "done" || lastServices.DetailKey != "services-already-active" || lastServices.Detail != "smbd" {
		t.Fatalf("services event = %+v, want done/services-already-active/smbd", lastServices)
	}
}
