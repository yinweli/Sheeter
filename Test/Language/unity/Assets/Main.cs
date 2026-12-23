using System;
using System.IO;
using System.Text;
using Newtonsoft.Json.Linq;
using UnityEngine;

/// <summary>以產生的 C# 程式碼載入資料，並把結果寫到參數 -result 指定的檔案</summary>
public static class Main
{
    [RuntimeInitializeOnLoadMethod(RuntimeInitializeLoadType.BeforeSceneLoad)]
    private static void Run()
    {
        var code = 1;
        var result = new StringBuilder();

        try
        {
            Func<string, string> read = name => Resources.Load<TextAsset>("SheetData/" + Path.GetFileNameWithoutExtension(name)).text;
            result.Append(Dump.All(read) + "---\n");

            foreach (var itor in JArray.Parse(Resources.Load<TextAsset>("failed").text))
            {
                result.Append((string)itor["Name"] + "\t" + Dump.Failed(read, (string)itor["Content"]) + "\n");
            } // foreach

            Dump.Check(read);
            result.Append("完成\n");
            code = 0;
        }
        catch (Exception error)
        {
            result.Append(error);
        } // try

        var argument = Environment.GetCommandLineArgs();
        File.WriteAllText(argument[Array.IndexOf(argument, "-result") + 1], result.ToString());
        Application.Quit(code);
    }
}
