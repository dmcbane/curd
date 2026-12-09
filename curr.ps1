Function Get-Curd-Directory {
  [CmdletBinding()]
    Param($arg)
      # 'curd get' treats $arg as a keyword even when it names a curd command.
      $content = if ($arg) {curd get $arg} Else {curd get}
      if ($LASTEXITCODE -ne 0) { return }
      if (-not $content) { Write-Error 'curd printed no directory'; return }
      Set-Location -LiteralPath "$content"
};Set-Alias curr Get-Curd-Directory -Description "Change the current directory to the selected curd directory."

# Tab completion for curr: suggest saved keywords from `curd ls -k`.
Register-ArgumentCompleter -CommandName Get-Curd-Directory -ParameterName arg -ScriptBlock {
    param($commandName, $parameterName, $wordToComplete, $commandAst, $fakeBoundParameters)
    (curd ls -k) -split '\s+' |
        Where-Object { $_ -and $_ -like "$wordToComplete*" } |
        ForEach-Object {
            [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
        }
}
