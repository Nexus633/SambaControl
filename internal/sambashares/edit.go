package sambashares

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"SambaClient/internal/remoteerr"
)

// ShareInput describes the share settings used for creation and editing.
type ShareInput struct {
	Name             string
	Path             string
	Comment          string
	ReadOnly         bool
	ValidUsers       string
	Options          ShareOptions
	GrantPermissions bool
	Deactivated      bool
}

// EditorRunner executes remote commands with optional stdin.
type EditorRunner interface {
	Execute(ctx context.Context, command, stdin string) (string, error)
}

var shareNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,31}$`)

// Create adds a new share as its own drop-in. Backups are retained for the
// configured number of days.
func Create(ctx context.Context, runner EditorRunner, input ShareInput) error {
	return CreateWithRetention(ctx, runner, input, DefaultBackupRetentionDays)
}

// CreateWithRetention adds a new share and prunes old backups.
func CreateWithRetention(ctx context.Context, runner EditorRunner, input ShareInput, retentionDays int) error {
	input.Name = strings.TrimSpace(input.Name)
	cleanPath, err := NormalizeSharePath(input.Path)
	if err != nil {
		return err
	}
	input.Path = cleanPath
	input.Options, err = NormalizeShareOptions(input.Options, input.ReadOnly)
	if err != nil {
		return err
	}
	if err := validateShare(input, true); err != nil {
		return err
	}
	input.Deactivated, err = resolveDeactivated(ctx, runner, input.ValidUsers, input.Options.GuestOK)
	if err != nil {
		return err
	}
	input.GrantPermissions = !input.ReadOnly && !input.Deactivated && strings.TrimSpace(input.ValidUsers) != ""
	if err := requireRoot(ctx, runner); err != nil {
		return err
	}
	if err := PrepareShareDirectory(ctx, runner, input.Path, input.ValidUsers, input.ReadOnly, input.Deactivated); err != nil {
		return err
	}
	setup, err := prepareShareSetup(ctx, runner)
	if err != nil {
		return err
	}
	if _, exists := setup.sources[strings.ToLower(input.Name)]; exists {
		return fmt.Errorf("Freigabe %q existiert bereits", input.Name)
	}
	if !input.Deactivated {
		if err := EnsureSELinuxShareContext(ctx, runner, input.Path); err != nil {
			return err
		}
	}
	dropInContent, err := renderShareSection(input)
	if err != nil {
		return err
	}
	changes := []fileChange{{path: shareDropInPath(input.Name), content: dropInContent}}
	if setup.needsMain {
		changes = append(changes, fileChange{path: setup.mainPath, content: setup.mainContent})
	}
	manifest := managedIncludesFor(setup, shareDropInPath(input.Name), dropInContent, "")
	if !setup.managedExists || manifest != setup.managedContent {
		changes = append(changes, fileChange{path: ManagedIncludesPath, content: manifest})
	}
	if !setup.globalExists {
		changes = append(changes, fileChange{path: GlobalConfigPath, content: setup.globalContent})
	}
	return applyFiles(ctx, runner, changes, setup.mainPath, func() error {
		return verifyShare(ctx, runner, setup.mainPath, input.Name, input)
	}, input.Name, retentionDays)
}

// Update changes an existing share. The share is stored in its own drop-in;
// a section still in the main configuration is migrated there in the same
// transaction. Special shares are managed by Samba and are not editable.
func Update(ctx context.Context, runner EditorRunner, name string, input ShareInput) error {
	return UpdateWithRetention(ctx, runner, name, input, DefaultBackupRetentionDays)
}

// UpdateWithRetention changes an existing share and prunes old backups.
func UpdateWithRetention(ctx context.Context, runner EditorRunner, name string, input ShareInput, retentionDays int) error {
	name = strings.TrimSpace(name)
	input.Name = name
	cleanPath, err := NormalizeSharePath(input.Path)
	if err != nil {
		return err
	}
	input.Path = cleanPath
	input.Options, err = NormalizeShareOptions(input.Options, input.ReadOnly)
	if err != nil {
		return err
	}
	if isSpecialShare(name) {
		return fmt.Errorf("Sonderfreigabe %q kann nicht bearbeitet werden", name)
	}
	if err := validateShare(input, false); err != nil {
		return err
	}
	input.Deactivated, err = resolveDeactivated(ctx, runner, input.ValidUsers, input.Options.GuestOK)
	if err != nil {
		return err
	}
	input.GrantPermissions = !input.ReadOnly && !input.Deactivated && strings.TrimSpace(input.ValidUsers) != ""
	if err := requireRoot(ctx, runner); err != nil {
		return err
	}
	if err := PrepareShareDirectory(ctx, runner, input.Path, input.ValidUsers, input.ReadOnly, input.Deactivated); err != nil {
		return err
	}
	setup, err := prepareShareSetup(ctx, runner)
	if err != nil {
		return err
	}
	source, ok := setup.sources[strings.ToLower(name)]
	if !ok {
		return fmt.Errorf("Freigabe %q wurde nicht gefunden", name)
	}
	if !input.Deactivated {
		if err := EnsureSELinuxShareContext(ctx, runner, input.Path); err != nil {
			return err
		}
	}
	dropInPath := shareDropInPath(name)
	dropInContent := source.dropInContent
	if source.isMain {
		dropInPath = shareDropInPath(name)
		dropInContent, err = renderShareSection(input)
	} else {
		dropInContent, err = renderUpdate(source.dropInContent, name, input)
	}
	if err != nil {
		return err
	}
	changes := []fileChange{{path: dropInPath, content: dropInContent}}
	if source.isMain || source.alsoMain {
		updatedMain, err := RenderDelete(setup.mainContent, name)
		if err != nil {
			return err
		}
		changes = append(changes, fileChange{path: setup.mainPath, content: updatedMain})
	}
	manifest := managedIncludesFor(setup, dropInPath, dropInContent, "")
	if !setup.managedExists || manifest != setup.managedContent {
		changes = append(changes, fileChange{path: ManagedIncludesPath, content: manifest})
	}
	if !setup.globalExists {
		changes = append(changes, fileChange{path: GlobalConfigPath, content: setup.globalContent})
	}
	return applyFiles(ctx, runner, changes, setup.mainPath, func() error {
		return verifyShare(ctx, runner, setup.mainPath, name, input)
	}, name, retentionDays)
}

func validateShare(input ShareInput, checkName bool) error {
	if checkName && !shareNamePattern.MatchString(input.Name) {
		return fmt.Errorf("Freigabename ist ungültig (Buchstaben, Ziffern, '.', '_' oder '-', max. 32 Zeichen, nicht mit '.' oder '-' beginnen)")
	}
	if strings.EqualFold(input.Name, "global") {
		return fmt.Errorf("global ist kein Freigabename")
	}
	if _, err := NormalizeSharePath(input.Path); err != nil {
		return err
	}
	if err := validateOptional(input.Comment); err != nil {
		return fmt.Errorf("Beschreibung: %w", err)
	}
	if err := validateOptional(input.ValidUsers); err != nil {
		return fmt.Errorf("Benutzer: %w", err)
	}
	return nil
}

func resolveDeactivated(ctx context.Context, runner EditorRunner, validUsers string, guestOK bool) (bool, error) {
	principals := parseAccessPrincipals(validUsers)
	if len(principals) == 0 {
		return !guestOK, nil
	}
	hasUser := false
	for _, item := range principals {
		if item.kind == 'u' {
			hasUser = true
			continue
		}
		members, err := groupMembers(ctx, runner, item.name)
		if err != nil {
			return false, fmt.Errorf("Gruppe %s: %w", item.name, err)
		}
		if len(members) > 0 {
			hasUser = true
		}
	}
	return !hasUser, nil
}

func verifyShare(ctx context.Context, runner EditorRunner, mainPath, name string, input ShareInput) error {
	out, err := runner.Execute(ctx, "testparm -s "+shellQuote(mainPath), "")
	if err != nil {
		return fmt.Errorf("effektive Konfiguration konnte nicht gelesen werden: %s", remoteerr.Clean(err.Error()))
	}
	for _, share := range ParseTestparmOutput(out) {
		if !strings.EqualFold(share.Name, name) {
			continue
		}
		if share.Path != input.Path {
			return fmt.Errorf("Pfad ist effektiv %q, erwartet %q", share.Path, input.Path)
		}
		if share.ReadOnly != input.ReadOnly {
			expected := "schreibbar"
			if input.ReadOnly {
				expected = "nur lesen"
			}
			return fmt.Errorf("Freigabe ist effektiv %s, erwartet wurde %s", accessState(share.ReadOnly), expected)
		}
		if input.Deactivated {
			if share.Available {
				return fmt.Errorf("Freigabe ist noch aktiv, erwartet wurde deaktiviert")
			}
			return nil
		}
		if !share.Available {
			return fmt.Errorf("Freigabe ist deaktiviert, erwartet wurde aktiv")
		}
		if strings.TrimSpace(share.ValidUsers) != strings.TrimSpace(input.ValidUsers) {
			return fmt.Errorf("Benutzer/Gruppen sind effektiv %q, erwartet %q", share.ValidUsers, input.ValidUsers)
		}
		if share.Hidden != input.Options.Hidden {
			return fmt.Errorf("Sichtbarkeit (browseable) ist effektiv %v, erwartet wurde versteckt=%v", !share.Hidden, input.Options.Hidden)
		}
		if share.RecycleBin != input.Options.RecycleBin {
			return fmt.Errorf("Papierkorb (vfs_recycle) ist effektiv %v, erwartet %v", share.RecycleBin, input.Options.RecycleBin)
		}
		if input.Options.RecycleBin {
			if share.RecycleDir != input.Options.RecycleDir {
				return fmt.Errorf("Papierkorb-Ordner ist effektiv %q, erwartet %q", share.RecycleDir, input.Options.RecycleDir)
			}
			if share.RecycleExcludeTemp != input.Options.RecycleExcludeTemp {
				return fmt.Errorf("Papierkorb-Temp-Ausschluss ist effektiv %v, erwartet %v", share.RecycleExcludeTemp, input.Options.RecycleExcludeTemp)
			}
			if share.HideRecycleDir != input.Options.HideRecycleDir {
				return fmt.Errorf("Papierkorb-Ordner versteckt ist effektiv %v, erwartet %v", share.HideRecycleDir, input.Options.HideRecycleDir)
			}
		}
		if share.MacOS != input.Options.MacOS {
			return fmt.Errorf("macOS-Modus (vfs_fruit) ist effektiv %v, erwartet %v", share.MacOS, input.Options.MacOS)
		}
		if share.TimeMachine != input.Options.TimeMachine {
			return fmt.Errorf("Time-Machine-Modus ist effektiv %v, erwartet %v", share.TimeMachine, input.Options.TimeMachine)
		}
		if share.ShowDotFiles != input.Options.ShowDotFiles {
			return fmt.Errorf("Punktdateien anzeigen ist effektiv %v, erwartet %v", share.ShowDotFiles, input.Options.ShowDotFiles)
		}
		if share.BlockJunkFiles != input.Options.BlockJunkFiles {
			return fmt.Errorf("Mülldateien blockieren ist effektiv %v, erwartet %v", share.BlockJunkFiles, input.Options.BlockJunkFiles)
		}
		if share.GuestOK != input.Options.GuestOK {
			return fmt.Errorf("Gastzugriff (guest ok) ist effektiv %v, erwartet %v", share.GuestOK, input.Options.GuestOK)
		}
		return nil
	}
	return fmt.Errorf("Freigabe %q nicht in der effektiven Konfiguration gefunden (Config: %s)", name, mainPath)
}

func accessState(readOnly bool) string {
	if readOnly {
		return "nur lesen"
	}
	return "schreibbar"
}

func validateOptional(value string) error {
	if strings.ContainsAny(value, "\r\n\x00") {
		return fmt.Errorf("enthält ungültige Zeilen oder Steuerzeichen")
	}
	return nil
}

func requireRoot(ctx context.Context, runner EditorRunner) error {
	user, userErr := runner.Execute(ctx, "id -un", "")
	uid, uidErr := runner.Execute(ctx, "id -u", "")
	if userErr != nil {
		return fmt.Errorf("Freigabenverwaltung benötigt root: %s", remoteerr.Clean(userErr.Error()))
	}
	if uidErr != nil {
		return fmt.Errorf("Freigabenverwaltung benötigt root: %s", remoteerr.Clean(uidErr.Error()))
	}
	if strings.TrimSpace(uid) == "0" {
		return nil
	}
	name := strings.TrimSpace(user)
	if name == "" {
		name = "unbekannt"
	}
	return fmt.Errorf("Freigabenverwaltung benötigt root; aktuell angemeldet als %s (uid %s). Verbinde dich mit einem root-Konto.", name, strings.TrimSpace(uid))
}
