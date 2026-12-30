[Setup]
AppName=zerok CLI
AppVersion=0.2.0
DefaultDirName={code:GetDefaultDir}
DefaultGroupName=zerok CLI
OutputBaseFilename=zerok-setup
Compression=lzma2
SolidCompression=yes
ChangesEnvironment=yes
PrivilegesRequired=lowest

[Files]
Source: "..\bin\zerok_windows_amd64.exe"; DestDir: "{app}"; DestName: "zerok.exe"; Flags: ignoreversion

[Registry]
Root: HKCU; Subkey: "Environment"; ValueType: expandsz; ValueName: "Path"; ValueData: "{olddata};{app}"; Check: NeedsAddPath('{app}')

[Code]
function GetDefaultDir(Param: string): string;
begin
  if DirExists('D:\') then
    Result := 'D:\software\zerok'
  else
    Result := ExpandConstant('{localappdata}\Programs\zerok');
end;

function NeedsAddPath(Param: string): boolean;
var
  OrigPath: string;
begin
  if not RegQueryStringValue(HKEY_CURRENT_USER, 'Environment', 'Path', OrigPath) then
  begin
    Result := True;
    exit;
  end;
  Result := Pos(';' + ExpandConstant(Param) + ';', ';' + OrigPath + ';') = 0;
end;
