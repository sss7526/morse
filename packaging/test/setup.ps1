# Tests the Windows setup program:
#   pwsh packaging/test/setup.ps1 OLD NEW
# OLD and NEW are folders that each hold the files of one release, as
# make installers writes them. It installs morse for the current user and
# removes it, so run it on a computer without morse.
param([string]$Old, [string]$New)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$dir = Join-Path $env:LOCALAPPDATA 'Programs\Morse'
$exe = Join-Path $dir 'morse.exe'
$link = Join-Path ([Environment]::GetFolderPath('Programs')) 'Morse.lnk'
$key = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\Morse'
$progress = Join-Path $env:APPDATA 'morse\morse.db'
$oldSetup = (Resolve-Path (Join-Path $Old 'morse_setup_amd64.exe')).Path
$newSetup = (Resolve-Path (Join-Path $New 'morse_setup_amd64.exe')).Path
$armSetup = (Resolve-Path (Join-Path $New 'morse_setup_arm64.exe')).Path

function Assert($Condition, [string]$Message) {
    if (-not $Condition) { throw "FAIL: $Message" }
}

function Install([string]$Setup) {
    (Start-Process $Setup -ArgumentList '/S' -Wait -PassThru).ExitCode
}

# WaitUntil waits up to 30 seconds for a condition.
function WaitUntil([scriptblock]$Condition, [string]$Message) {
    foreach ($i in 1..60) {
        if (& $Condition) { return }
        Start-Sleep -Milliseconds 500
    }
    throw "FAIL: $Message"
}

# Uninstall returns once the uninstaller, which goes on in a copy of itself, has
# removed its own entry.
function Uninstall {
    Start-Process (Join-Path $dir 'uninstall.exe') -ArgumentList '/S' -Wait
    WaitUntil { -not (Test-Path $key) -and -not (Test-Path $dir) } 'the uninstaller left files or its entry'
}

function Get-UserPath {
    $environment = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment')
    $environment.GetValue('Path', $null, 'DoNotExpandEnvironmentNames')
    $environment.Close()
}

# Set-UserPath writes the Path unexpanded, or removes it for $null.
function Set-UserPath($Value) {
    $environment = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
    if ($null -eq $Value) {
        $environment.DeleteValue('Path', $false)
    } else {
        $environment.SetValue('Path', $Value, 'ExpandString')
    }
    $environment.Close()
}

Assert (-not (Test-Path $dir)) 'morse is already installed here'
$runnersPath = Get-UserPath
$plain = '%USERPROFILE%\go\bin;C:\Tools'
try {
    New-Item -ItemType Directory -Force (Split-Path $progress) | Out-Null
    Set-Content $progress 'progress'

    Set-UserPath $plain
    Assert ((Install $oldSetup) -eq 0) 'the first install'
    $was = & $exe version
    Assert ((Get-UserPath) -ceq "$plain;$dir") "the Path is $(Get-UserPath)"
    $shortcut = (New-Object -ComObject WScript.Shell).CreateShortcut($link)
    Assert ($shortcut.TargetPath -eq $exe -and $shortcut.Arguments -eq '-hold') 'the Start menu entry'
    Assert (Test-Path (Join-Path $dir 'licenses\go\LICENSE')) 'no licenses'
    $entry = Get-ItemProperty $key
    Assert ("morse v$($entry.DisplayVersion)" -eq $was) "Installed apps shows $($entry.DisplayVersion)"
    Assert ($entry.EstimatedSize -gt 1000) "Installed apps shows $($entry.EstimatedSize) KB"
    'ok: install'

    $before = Get-FileHash $exe
    Assert ((Install $oldSetup) -eq 0) 'the same version again'
    Assert ((Get-FileHash $exe).Hash -eq $before.Hash) 'the program changed'
    Assert ((Get-UserPath) -ceq "$plain;$dir") 'the Path changed'
    'ok: the same version again'

    Assert ((Install $newSetup) -eq 0) 'the update'
    $now = & $exe version
    Assert ($was -ne $now) "both releases are $now"
    Assert ("morse v$((Get-ItemProperty $key).DisplayVersion)" -eq $now) 'Installed apps shows the old version'
    Assert ((Get-UserPath) -ceq "$plain;$dir") 'the Path changed'
    'ok: an update'

    Assert ((Install $oldSetup) -eq 0) 'an older version'
    Assert ((& $exe version) -eq $was) 'the older version is not there'
    'ok: an older version'

    # The progress file above is not a database, so -hold keeps morse waiting
    # after its error, as a learner's open window does.
    Start-Process $link
    WaitUntil { Get-Process morse -ErrorAction SilentlyContinue } 'the Start menu entry opens no morse'
    $process = Get-Process morse
    Start-Sleep -Seconds 2
    Assert (-not $process.HasExited) 'the window did not stay open'
    Assert ((Install $newSetup) -eq 2) 'the setup did not stop while morse runs'
    Assert ((& $exe version) -eq $was) 'the running program changed'
    Start-Process (Join-Path $dir 'uninstall.exe') -ArgumentList '/S' -Wait
    Start-Sleep -Seconds 3
    Assert ((Test-Path $exe) -and (Test-Path $key)) 'the uninstaller did not stop while morse runs'
    $process | Stop-Process
    $process.WaitForExit()
    Assert ((Install $newSetup) -eq 0) 'the update after morse quit'
    'ok: while morse runs'

    Uninstall
    Assert (-not (Test-Path $link)) 'the Start menu entry is still there'
    Assert ((Get-UserPath) -ceq $plain) "the Path is $(Get-UserPath)"
    Assert (Test-Path $progress) 'the progress is gone'
    'ok: uninstall keeps the progress'

    Set-UserPath $null
    Assert ((Install $newSetup) -eq 0) 'the install without a Path'
    Assert ((Get-UserPath) -ceq $dir) "the Path is $(Get-UserPath)"
    Uninstall
    Assert ($null -eq (Get-UserPath)) 'an empty Path stayed'
    'ok: a user without a Path'

    $long = (1..150 | ForEach-Object { "C:\Some\Long\Folder$_" }) -join ';'
    Set-UserPath $long
    Assert ((Install $newSetup) -eq 0) 'the install with a long Path'
    Assert ((Get-UserPath) -ceq $long) 'the install changed a long Path'
    Uninstall
    Assert ((Get-UserPath) -ceq $long) 'the uninstall changed a long Path'
    'ok: a long Path'

    if ($env:PROCESSOR_ARCHITECTURE -eq 'AMD64') {
        Assert ((Install $armSetup) -eq 2) 'the ARM setup did not stop on this PC'
        Assert (-not (Test-Path $dir)) 'the ARM setup left files'
        'ok: the ARM setup stops on a PC'
    }
} finally {
    Set-UserPath $runnersPath
}
