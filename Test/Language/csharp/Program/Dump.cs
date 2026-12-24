using System;
using System.Collections.Generic;
using System.Globalization;
using System.IO;
using System.Linq;
using System.Text;
using Sheeter = SheeterData.Sheeter; // 測試的表格與系統類別同名, 所以不引用整個命名空間
using Value = SheeterData.Value;

/// <summary>以產生的 C# 程式碼載入資料，並輸出成各語言相同的文字；.NET 與 Unity 驗收共用</summary>
public static class Dump
{
    /// <summary>輸出所有內容</summary>
    public static string All(Func<string, string> read)
    {
        var data = Sheeter.Load(read);
        var result = new StringBuilder();

        foreach (var k in data.Value.Keys())
        {
            var item = data.Value.Get(k);
            result.Append("Value " + Text(item.ID) + "\n");
            result.Append("  Flag=" + Text(item.Flag) + "\n");
            result.Append("  Count=" + Text(item.Count) + "\n");
            result.Append("  Big=" + Text(item.Big) + "\n");
            result.Append("  Rate=" + Text(item.Rate) + "\n");
            result.Append("  Far=" + Text(item.Far) + "\n");
            result.Append("  Text=" + Text(item.Text) + "\n");
            result.Append("  FlagList=" + List(item.FlagList, Text) + "\n");
            result.Append("  CountList=" + List(item.CountList, Text) + "\n");
            result.Append("  BigList=" + List(item.BigList, Text) + "\n");
            result.Append("  RateList=" + List(item.RateList, Text) + "\n");
            result.Append("  FarList=" + List(item.FarList, Text) + "\n");
            result.Append("  TextList=" + List(item.TextList, Text) + "\n");
        } // foreach

        foreach (var k in data.Word.Keys())
        {
            result.Append("Word " + Text(data.Word.Get(k).ID) + " " + Text(data.Word.Get(k).Text) + "\n");
        } // foreach

        foreach (var k in data.Near.Keys())
        {
            result.Append("Near " + Text(data.Near.Get(k).ID) + "\n");
        } // foreach

        foreach (var k in data.Far.Keys())
        {
            var item = data.Far.Get(k);
            result.Append("Far " + Text(item.ID) + " " + Text(item.Big) + " " + List(item.BigList, Text) + "\n");
        } // foreach

        return result.ToString();
    }

    /// <summary>載入一個失敗的案例，回傳錯誤；content 是 null 時表示沒有這個檔案</summary>
    public static string Failed(Func<string, string> read, string content)
    {
        try
        {
            Sheeter.Load(name => name == "sample.json" ? content : read(name));
            return "接受";
        }
        catch (InvalidDataException error)
        {
            return "拒絕 " + error.Message.Replace("\r", "").Replace("\n", " ");
        } // try
    }

    /// <summary>確認其他規則，有錯時丟出例外</summary>
    public static void Check(Func<string, string> read)
    {
        var name = new List<string>();
        var data = Sheeter.Load(itor =>
        {
            name.Add(itor);
            return read(itor);
        });
        Require(name.SequenceEqual(Sheeter.FileName), "FileName 必須與讀取的檔名相同");
        Require(data.Value.Get(99) == null && data.Word.Get("none") == null, "沒有這個索引時必須是 null");
        Require(data.Word.Get(null) == null, "Get(null) 必須是 null");
        Require(new Value().Text == "" && new Value().TextList.Length == 0, "初始值不可是 null");

        var cause = new IOException("無法讀取");

        try
        {
            Sheeter.Load(itor => throw cause);
            Require(false, "read 丟出例外時必須失敗");
        }
        catch (InvalidDataException error)
        {
            Require(error.InnerException == cause && error.Message.Contains(".json"), "必須保留原本的例外");
        } // try
    }

    private static void Require(bool condition, string message)
    {
        if (condition == false)
        {
            throw new InvalidOperationException(message);
        } // if
    }

    private static string Text(bool value) => value ? "true" : "false";

    private static string Text(int value) => value.ToString(CultureInfo.InvariantCulture);

    private static string Text(long value) => value.ToString(CultureInfo.InvariantCulture);

    // 浮點數輸出二進位的內容, 避免各語言的寫法不同
    private static string Text(float value) => BitConverter.ToInt32(BitConverter.GetBytes(value), 0).ToString("X8", CultureInfo.InvariantCulture);

    private static string Text(double value) => BitConverter.DoubleToInt64Bits(value).ToString("X16", CultureInfo.InvariantCulture);

    private static string Text(string value) => value == null ? "null" : "\"" + value.Replace("\\", "\\\\").Replace("\"", "\\\"").Replace("\n", "\\n").Replace("\t", "\\t") + "\"";

    private static string List<T>(T[] value, Func<T, string> text) => value == null ? "null" : "[" + string.Join(", ", value.Select(text)) + "]";
}
