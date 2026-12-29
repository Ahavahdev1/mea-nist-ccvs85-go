$ErrorActionPreference = "Stop"
$root = $PSScriptRoot

$suites = @(
    @{ Name = "NC101A (Nucleus Math)";   Dir = "01_NUCLEUS_MATH\nc101a";  Exe = "nc101a.exe"; Extra = $false },
    @{ Name = "IX101A (Indexed VSAM)";   Dir = "02_INDEXED_VSAM\ix101a";  Exe = "ix101a.exe"; Extra = $true  },
    @{ Name = "IC101A (Inter-Program)*"; Dir = "03_INTER_PROGRAM\ic101a"; Exe = "ic101a.exe"; Extra = $false }
)

foreach ($s in $suites) {
    Write-Host "`n=== $($s.Name) ===" -ForegroundColor Cyan
    $dir = Join-Path $root $s.Dir
    Push-Location $dir
    go build -o $s.Exe .
    $rep = Join-Path $dir "dd_xxxxx055_run.txt"
    if (Test-Path $rep) { Remove-Item $rep }
    $env:COBOL_DD_XXXXX055 = $rep
    if ($s.Extra) {
        $p24 = Join-Path $dir "dd_xxxxp024_run.txt"
        if (Test-Path $p24) { Remove-Item $p24 }
        $env:COBOL_DD_XXXXP024 = $p24
        $env:COBOL_DD_XXXXX062 = Join-Path $dir "dd_xxxxx062_run.txt"
    }
    & (Join-Path $dir $s.Exe)
    Get-Content $rep | Select-String -Pattern "END OF TEST|TESTS WERE|TEST\(S\)" | ForEach-Object { $_.Line.Trim() }
    if ($s.Extra -and (Test-Path $p24)) {
        $rows = Get-Content $p24
        Write-Host "Indexed VSAM records written: $($rows.Count)"
    }
    Pop-Location
}
