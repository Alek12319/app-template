; Inno Setup 安装脚本（Inno Setup 6）
;
; 编译：wails3 package GOOS=windows（内部调用 ISCC，见 build/windows/Taskfile.yml）
; 也可用预定义变量覆盖默认值：
;   ISCC /DInstallScope=user /DMyAppVersion=1.2.0 setup.iss
;
; 发版时改版本：优先由 Taskfile 传入 /DMyAppVersion（见根 Taskfile.yml 的 APP_VERSION）。
; 派生新项目后建议重新生成 AppId（卸载注册表唯一标识）：[guid]::NewGuid()

#ifndef MyAppName
  #define MyAppName "app-template"
#endif
#ifndef MyAppVersion
  #define MyAppVersion "0.1.0"
#endif

[Setup]
; 卸载注册表唯一标识，派生新项目后请重新生成
AppId={{C2F91952-45EE-4BD1-9546-03123D59256F}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppPublisher=My Company
; exe 版本资源需四段式，Inno 会自动补 .0
VersionInfoVersion={#MyAppVersion}.0

; 安装范围：默认 machine（Program Files，需要管理员）；
; /DInstallScope=user 时装到用户目录，免管理员权限
#ifdef InstallScope
  #if InstallScope == "user"
    PrivilegesRequired=lowest
    DefaultDirName={localappdata}\Programs\{#MyAppName}
  #endif
#else
  DefaultDirName={autopf}\{#MyAppName}
#endif

DefaultGroupName={#MyAppName}
UninstallDisplayIcon={app}\{#MyAppName}.exe
; 安装向导第二页展示的许可证（改 license.txt 即可换内容）
LicenseFile=license.txt
OutputDir=..\..\..\bin
OutputBaseFilename={#MyAppName}-setup
Compression=lzma2
SolidCompression=yes
; 现代向导样式，Inno 6.3+ 自动跟随系统暗色模式
WizardStyle=modern
; 64 位系统上以 64 位模式安装（装到 Program Files 而非 Program Files (x86)）
ArchitecturesInstallIn64BitMode=x64compatible

[Languages]
; 简体中文语言文件已随模板内置（Inno Setup 6.5+ 官方翻译）
Name: "zh"; MessagesFile: "ChineseSimplified.isl"

[Tasks]
Name: "desktopicon"; Description: "创建桌面快捷方式"; GroupDescription: "附加任务:"

[Files]
; 主程序（wails3 build 的产物）
Source: "..\..\..\bin\{#MyAppName}.exe"; DestDir: "{app}"; Flags: ignoreversion
; CGO 依赖的运行时 DLL（放在项目根目录即可；没有则跳过）
Source: "..\..\..\*.dll"; DestDir: "{app}"; Flags: ignoreversion skipifsourcedoesntexist
; WebView2 运行时引导程序（已安装时自动跳过）
Source: "MicrosoftEdgeWebview2Setup.exe"; DestDir: "{tmp}"; Flags: deleteafterinstall

[Icons]
Name: "{group}\{#MyAppName}"; Filename: "{app}\{#MyAppName}.exe"
Name: "{group}\卸载 {#MyAppName}"; Filename: "{uninstallexe}"
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\{#MyAppName}.exe"; Tasks: desktopicon

[Run]
; 安装 WebView2 运行时（静默，幂等——已安装时直接跳过）
Filename: "{tmp}\MicrosoftEdgeWebview2Setup.exe"; Parameters: "/silent /install"; StatusMsg: "正在安装 WebView2 运行时..."; Flags: waituntilterminated
; 完成页可勾选启动应用
Filename: "{app}\{#MyAppName}.exe"; Description: "立即运行 {#MyAppName}"; Flags: nowait postinstall skipifsilent
