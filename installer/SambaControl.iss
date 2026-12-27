; Samba Control installer (Inno Setup 6)
; Build from the repository root:
;   iscc installer\SambaControl.iss

#define AppName "Samba Control"
#ifndef AppVersion
  #define AppVersion "1.0.0"
#endif
#define AppPublisher "Nexus633"
#define AppURL "https://github.com/Nexus633/SambaControl"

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

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked

[Files]
Source: "..\build\bin\SambaControl.exe"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\{#AppName}"; Filename: "{app}\SambaControl.exe"
Name: "{autodesktop}\{#AppName}"; Filename: "{app}\SambaControl.exe"; Tasks: desktopicon

[Run]
Filename: "{app}\SambaControl.exe"; Description: "{cm:LaunchProgram,{#AppName}}"; Flags: nowait postinstall skipifsilent