; Samba Control installer (Inno Setup 6)
; Build from the repository root:
;   iscc installer\SambaControl.iss

#define AppName "Samba Control"
#ifndef AppVersion
  #define AppVersion "1.0.0"
#endif
#define AppPublisher "Nexus633"
#define AppURL "https://github.com/Nexus633/SambaControl"
#define AppUninstallKey "Software\Microsoft\Windows\CurrentVersion\Uninstall\{8D3B7C2A-6F4E-4A1B-9C5D-2E7A9F0B4C61}_is1"

[Setup]
AppId={{8D3B7C2A-6F4E-4A1B-9C5D-2E7A9F0B4C61}
AppName={#AppName}
AppVersion={#AppVersion}
AppVerName={#AppName} {#AppVersion}
AppPublisher={#AppPublisher}
AppPublisherURL={#AppURL}
AppSupportURL={#AppURL}
AppUpdatesURL={#AppURL}/releases
VersionInfoVersion={#AppVersion}.0
VersionInfoCopyright=Copyright (c) 2026 {#AppPublisher}
VersionInfoDescription={#AppName} Setup
UninstallDisplayName={#AppName}
DefaultDirName={localappdata}\Programs\Samba Control
DefaultGroupName={#AppName}
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
OutputDir=dist
OutputBaseFilename=SambaControl-{#AppVersion}-setup
SetupIconFile=..\build\windows\icon.ico
UninstallDisplayIcon={app}\SambaControl.exe
Compression=lzma2/ultra64
SolidCompression=yes
WizardStyle=modern
LicenseFile=..\LICENSE
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
ShowLanguageDialog=no
CloseApplications=yes
RestartApplications=no
UsedUserAreasWarning=no

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"
Name: "german"; MessagesFile: "compiler:Languages\German.isl"

[CustomMessages]
english.AutostartTask=Start {#AppName} automatically with Windows
german.AutostartTask={#AppName} automatisch mit Windows starten
english.UpdaterTitle={#AppName} Updater
german.UpdaterTitle={#AppName} Updater
english.UpdaterWelcomeHeadline=Welcome to the {#AppName} Updater
german.UpdaterWelcomeHeadline=Willkommen beim {#AppName} Updater
english.UpdaterWelcomeText=This will update {#AppName} to version {#AppVersion} on your computer. Your existing settings, server profiles, and startup options will be preserved.
german.UpdaterWelcomeText=Dieser Assistent aktualisiert {#AppName} auf Version {#AppVersion}. Ihre bestehenden Einstellungen, Serverprofile und Autostart-Optionen bleiben erhalten.
english.UpdaterReadyLabel=Setup is now ready to update {#AppName} on your computer to version {#AppVersion}. Your existing settings, server profiles, and startup options will be preserved.
german.UpdaterReadyLabel=Der Updater ist bereit, {#AppName} auf Version {#AppVersion} zu aktualisieren. Bestehende Einstellungen, Serverprofile und Autostart-Optionen bleiben erhalten.
english.UpdaterInstallingLabel=Please wait while {#AppName} is updated on your computer.
german.UpdaterInstallingLabel=Bitte warten Sie, während {#AppName} auf Ihrem Computer aktualisiert wird.
english.UpdaterFinishedHeading={#AppName} Update Complete
german.UpdaterFinishedHeading={#AppName} wurde aktualisiert
english.UpdaterFinishedText={#AppName} has been updated to version {#AppVersion}. Click Finish to close the Updater.
german.UpdaterFinishedText={#AppName} wurde erfolgreich auf Version {#AppVersion} aktualisiert. Klicken Sie auf „Fertigstellen“, um den Updater zu schließen.

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked; Check: not IsUpgrade
Name: "autostart"; Description: "{cm:AutostartTask}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked; Check: not IsUpgrade

[Files]
Source: "..\build\bin\SambaControl.exe"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\{#AppName}"; Filename: "{app}\SambaControl.exe"
Name: "{autodesktop}\{#AppName}"; Filename: "{app}\SambaControl.exe"; Tasks: desktopicon

[Registry]
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueName: "SambaControl"; ValueType: string; ValueData: """{app}\SambaControl.exe"" --autostart"; Tasks: autostart; Flags: uninsdeletevalue
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueName: "SambaControl"; Flags: dontcreatekey uninsdeletevalue

[Run]
Filename: "{app}\SambaControl.exe"; Description: "{cm:LaunchProgram,{#AppName}}"; Flags: nowait postinstall skipifsilent

[Code]
function RegisterWindowMessage(lpString: String): Cardinal;
  external 'RegisterWindowMessageW@user32.dll stdcall';

procedure CloseRunningAppForMaintenance();
var
  Hwnd: HWND;
  LegacyHwnd: HWND;
  ShutdownMsg: Cardinal;
  Retries: Integer;
begin
  Hwnd := FindWindowByClassName('SambaControlTrayWindow');
  if Hwnd <> 0 then
  begin
    ShutdownMsg := RegisterWindowMessage('SambaControl_RequestShutdown');
    if ShutdownMsg <> 0 then
      PostMessage(Hwnd, ShutdownMsg, 0, 0)
    else
      PostMessage(Hwnd, $0010, 0, 0);

    Retries := 0;
    while (FindWindowByClassName('SambaControlTrayWindow') <> 0) and (Retries < 50) do
    begin
      Sleep(100);
      Retries := Retries + 1;
    end;
    Sleep(400);
    Exit;
  end;

  LegacyHwnd := FindWindowByWindowName('Samba Control');
  if LegacyHwnd <> 0 then
  begin
    PostMessage(LegacyHwnd, $0010, 0, 0);
    Retries := 0;
    while (FindWindowByWindowName('Samba Control') <> 0) and (Retries < 20) do
    begin
      Sleep(100);
      Retries := Retries + 1;
    end;
    Sleep(300);
  end;
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  CloseRunningAppForMaintenance();
  Result := '';
end;

function InitializeUninstall(): Boolean;
begin
  CloseRunningAppForMaintenance();
  Result := True;
end;

function IsUpgrade(): Boolean;
begin
  Result :=
    RegKeyExists(HKCU, '{#AppUninstallKey}') or
    RegKeyExists(HKLM, '{#AppUninstallKey}');
end;

function ShouldSkipPage(PageID: Integer): Boolean;
begin
  Result := IsUpgrade() and (PageID = wpSelectTasks);
end;

procedure InitializeWizard();
begin
  if IsUpgrade() then
  begin
    WizardForm.Caption := ExpandConstant('{cm:UpdaterTitle}');
    WizardForm.WelcomeLabel1.Caption := ExpandConstant('{cm:UpdaterWelcomeHeadline}');
    WizardForm.WelcomeLabel2.Caption := ExpandConstant('{cm:UpdaterWelcomeText}');
  end;
end;

procedure CurPageChanged(CurPageID: Integer);
begin
  if not IsUpgrade() then
    Exit;

  WizardForm.Caption := ExpandConstant('{cm:UpdaterTitle}');

  if CurPageID = wpReady then
    WizardForm.ReadyLabel.Caption := ExpandConstant('{cm:UpdaterReadyLabel}')
  else if CurPageID = wpInstalling then
    WizardForm.StatusLabel.Caption := ExpandConstant('{cm:UpdaterInstallingLabel}')
  else if CurPageID = wpFinished then
  begin
    WizardForm.FinishedHeadingLabel.Caption := ExpandConstant('{cm:UpdaterFinishedHeading}');
    WizardForm.FinishedLabel.Caption := ExpandConstant('{cm:UpdaterFinishedText}');
  end;
end;
