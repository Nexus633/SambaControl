package appcore

import (
	"SambaClient/internal/sambalogs"
	"SambaClient/internal/sambashares"
)

// GetSambaLogs reads recent Samba service logs through the active SSH session.
func (a *App) GetSambaLogs(profileID string, lines int) (sambalogs.Result, error) {
	return a.GetSambaLogsFromSource(profileID, lines, sambalogs.SourceAuto, "")
}

// GetSambaLogsFromSource reads recent Samba logs from a selected source
// (auto, journald, smbd, or client) and optional per-client log filename.
func (a *App) GetSambaLogsFromSource(profileID string, lines int, source, clientFile string) (sambalogs.Result, error) {
	runner, err := a.remoteRunner(profileID)
	if err != nil {
		return sambalogs.Result{}, err
	}
	if lines < 1 {
		lines = 200
	}
	if lines > 2000 {
		lines = 2000
	}
	ctx, cancel := a.commandContext()
	defer cancel()
	logFile, _ := sambashares.EffectiveParameter(ctx, runner, "log file")
	result, err := sambalogs.FetchWithOptions(ctx, runner, sambalogs.Options{
		Lines:      lines,
		LogFile:    logFile,
		Source:     source,
		ClientFile: clientFile,
	})
	if err != nil {
		if a.logs != nil {
			a.logs.Error("log.sambaLogsReadFailed", profileID+": "+err.Error())
		}
		return result, err
	}
	if result.Warning != "" && a.logs != nil {
		a.logs.Info("log.sambaLogsUnavailable", profileID+": "+result.Warning)
	}
	return result, nil
}
