using System;
using System.Globalization;
using System.IO;
using System.Text;
using Newtonsoft.Json.Linq;

// 以產生的 C# 程式碼載入資料, 說明見 Test/language_test.go
Func<string, string> read = name => File.ReadAllText(Path.Combine(args[0], name));
var output = new StreamWriter(Console.OpenStandardOutput(), new UTF8Encoding(false)) { NewLine = "\n" };
var expected = Dump.All(read);
output.Write(expected);
output.WriteLine("---");

foreach (var itor in JArray.Parse(File.ReadAllText(args[1])))
{
    output.WriteLine((string)itor["Name"] + "\t" + Dump.Failed(read, (string)itor["Content"]));
} // foreach

output.Flush();
Dump.Check(read);

// 結果不受地區設定影響; 這些地區的小數點, 負號或文字順序不同
foreach (var itor in new[] { "de-DE", "ar-SA", "sv-SE", "tr-TR" })
{
    CultureInfo.CurrentCulture = new CultureInfo(itor);

    if (Dump.All(read) != expected)
    {
        throw new InvalidOperationException("地區設定 " + itor + " 的結果不同");
    } // if
} // foreach
