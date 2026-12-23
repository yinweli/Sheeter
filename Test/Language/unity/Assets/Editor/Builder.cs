using System;
using UnityEditor;
using UnityEditor.Build;
using UnityEditor.Build.Reporting;
using UnityEditor.SceneManagement;

/// <summary>以 IL2CPP 與最高的程式碼裁剪打包，由 Test/language_test.go 執行</summary>
public static class Builder
{
    /// <summary>打包成 Windows 程式</summary>
    public static void Windows()
    {
        Run(BuildTarget.StandaloneWindows64, NamedBuildTarget.Standalone, "Output/Game.exe");
    }

    /// <summary>打包成 Android 程式，在 x86-64 的模擬器執行</summary>
    public static void Android()
    {
        PlayerSettings.SetApplicationIdentifier(NamedBuildTarget.Android, "com.sheeter.test");
        PlayerSettings.Android.targetArchitectures = AndroidArchitecture.X86_64;
        Run(BuildTarget.Android, NamedBuildTarget.Android, "Output/Game.apk");
    }

    private static void Run(BuildTarget target, NamedBuildTarget name, string path)
    {
        const string scene = "Assets/Main.unity";
        EditorSceneManager.SaveScene(EditorSceneManager.NewScene(NewSceneSetup.EmptyScene), scene);
        PlayerSettings.SetScriptingBackend(name, ScriptingImplementation.IL2CPP);
        PlayerSettings.SetManagedStrippingLevel(name, ManagedStrippingLevel.High);
        var report = BuildPipeline.BuildPlayer(new[] { scene }, path, target, BuildOptions.None);

        if (report.summary.result != BuildResult.Succeeded)
        {
            throw new InvalidOperationException("打包失敗");
        } // if
    }
}
