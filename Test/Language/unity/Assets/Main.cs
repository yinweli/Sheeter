using System;
using System.IO;
using System.Text;
using Newtonsoft.Json.Linq;
using UnityEngine;

/// <summary>以產生的 C# 程式碼載入資料，並把結果寫到檔案；參數是 -case 與 -result</summary>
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

            foreach (var itor in JArray.Parse(File.ReadAllText(Argument("-case"))))
            {
                result.Append((string)itor["Name"] + "\t" + Dump.Failed(read, (string)itor["Content"]) + "\n");
            } // foreach

            Dump.Check(read);
            code = 0;
        }
        catch (Exception error)
        {
            result.Append(error);
        } // try

        File.WriteAllText(Argument("-result"), result.ToString());
        Application.Quit(code);
    }

    private static string Argument(string name)
    {
        var list = Environment.GetCommandLineArgs();
        return list[Array.IndexOf(list, name) + 1];
    }
}
