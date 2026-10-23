// Copyright (c) 2026 MANA-Learn contributors; SPDX-License-Identifier: MIT
// Read-only owned-window readiness probe. Keeps one startup clock across
// transient UIA tree replacement; unrelated errors remain failures.
using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.IO;
using System.Text;
using System.Threading;
using System.Web.Script.Serialization;
using System.Windows.Automation;

public static class UiaProbe {
    [MTAThread]
    public static int Main(string[] args) {
        var result = new Dictionary<string, object>();
        int code = 1, rootRetries = 0, unavailableElements = 0;
        try {
            long started = args.Length > 3 ? long.Parse(args[3]) : Stopwatch.GetTimestamp();
            var deadline = Stopwatch.StartNew();
            while (true) {
                AutomationElementCollection elements;
                try {
                    var root = AutomationElement.FromHandle(new IntPtr(long.Parse(args[0])));
                    elements = root.FindAll(TreeScope.Descendants, Condition.TrueCondition);
                } catch (ElementNotAvailableException e) {
                    rootRetries++;
                    result["markerFound"] = false;
                    result["lastTransientError"] = e.GetType().FullName;
                    if (deadline.ElapsedMilliseconds >= 15000) {
                        result["error"] = "UIA root did not become available within the existing deadline";
                        code = 2;
                        break;
                    }
                    Thread.Sleep(75);
                    continue;
                }
                bool found = false, noFolder = false;
                int patterns = 0;
                var names = new List<string>();
                foreach (AutomationElement element in elements) {
                    try {
                        string name = element.Current.Name;
                        if (name == "No Folder Open") noFolder = true;
                        if (names.Count < 25) names.Add(name);
                        object pattern;
                        if (!found && element.TryGetCurrentPattern(TextPattern.Pattern, out pattern)) {
                            patterns++;
                            if (((TextPattern)pattern).DocumentRange.GetText(65536).Contains(args[1])) found = true;
                        }
                    } catch (ElementNotAvailableException) { unavailableElements++; }
                }
                result["markerFound"] = found;
                result["nodes"] = elements.Count;
                result["textPatterns"] = patterns;
                result["sampleNames"] = names;
                result["noFolderOpen"] = noFolder;
                result["textDetectedMs"] = (Stopwatch.GetTimestamp() - started) * 1000.0 / Stopwatch.Frequency;
                code = found && !noFolder ? 0 : 2;
                if (code == 0 || deadline.ElapsedMilliseconds >= 15000) break;
                Thread.Sleep(75);
            }
        } catch (Exception e) {
            result["markerFound"] = false;
            result["error"] = e.ToString();
        }
        result["rootUnavailableRetries"] = rootRetries;
        result["unavailableElements"] = unavailableElements;
        result["probeVersion"] = "root-retry-mta-v2";
        File.WriteAllText(args[2], new JavaScriptSerializer().Serialize(result), new UTF8Encoding(false));
        return code;
    }
}
