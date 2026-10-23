# Copyright (c) 2026 MANA-Learn contributors
# SPDX-License-Identifier: MIT
Set-StrictMode -Version Latest
function Find-ManaSleepPair {
    param([Parameter(Mandatory)][AllowEmptyCollection()][object[]]$Events,
          [Parameter(Mandatory)][DateTimeOffset]$Start,
          [Parameter(Mandatory)][DateTimeOffset]$End)
    if ($End -le $Start) { throw 'Invalid sleep observation interval' }
    $rows=@($Events | Where-Object {
        $_.ProviderName -eq 'Microsoft-Windows-Kernel-Power' -and
        [DateTimeOffset]$_.TimeCreated -ge $Start -and [DateTimeOffset]$_.TimeCreated -le $End
    } | Sort-Object { [DateTimeOffset]$_.TimeCreated },RecordId)
    foreach($entry in $rows){
        $resumeId=switch([int]$entry.Id){42{107}506{507}default{0}}
        if(-not $resumeId){continue}
        # Choose the first later transition, rejecting nested/missing entry/exit pairs.
        $next=@($rows | Where-Object {
            [long]$_.RecordId -gt [long]$entry.RecordId -and
            [DateTimeOffset]$_.TimeCreated -ge [DateTimeOffset]$entry.TimeCreated -and
            [int]$_.Id -in @(42,107,506,507)
        } | Select-Object -First 1)
        if($next.Count -and [int]$next[0].Id -eq $resumeId){
            return [ordered]@{entry=$entry;resume=$next[0];kind=$(if($entry.Id -eq 506){'modern-standby'}else{'system-sleep'})}
        }
    }
    throw 'No ordered actual system sleep/resume pair in the active output interval'
}
Export-ModuleMember -Function Find-ManaSleepPair
