using System;
using UnityEditor;
using UnityEditor.Build;
using UnityEditor.Build.Reporting;
using UnityEditor.SceneManagement;

/// <summary>以 IL2CPP 與最高的程式碼裁剪打包，由 Test/language_test.go 執行</summary>
public static class Builder
{
    public static void Run()
    {
        const string scene = "Assets/Main.unity";
        EditorSceneManager.SaveScene(EditorSceneManager.NewScene(NewSceneSetup.EmptyScene), scene);
        PlayerSettings.SetScriptingBackend(NamedBuildTarget.Standalone, ScriptingImplementation.IL2CPP);
        PlayerSettings.SetManagedStrippingLevel(NamedBuildTarget.Standalone, ManagedStrippingLevel.High);
        var report = BuildPipeline.BuildPlayer(new[] { scene }, "Output/Game.exe", BuildTarget.StandaloneWindows64, BuildOptions.None);

        if (report.summary.result != BuildResult.Succeeded)
        {
            throw new InvalidOperationException("打包失敗");
        } // if
    }
}
