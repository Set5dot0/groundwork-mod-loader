using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Globalization;
using System.IO;
using System.Runtime.Serialization;
using System.Runtime.Serialization.Json;
using System.Security.Cryptography;
using System.Text;
using System.Threading;

namespace QuarryRailway
{
    [DataContract]
    internal sealed class CompanionSettings
    {
        [DataMember(Name = "volume")]
        internal double? Volume;

        [DataMember(Name = "assets_dir")]
        internal string AssetsDirectory;

        [DataMember(Name = "whistle_key")]
        internal string WhistleKey;

        [DataMember(Name = "profiles", IsRequired = true)]
        internal Dictionary<string, uint> Profiles;

        internal static CompanionSettings Load(string path)
        {
            DataContractJsonSerializer parser = new DataContractJsonSerializer(
                typeof(CompanionSettings),
                new DataContractJsonSerializerSettings { UseSimpleDictionaryFormat = true });
            CompanionSettings settings;
            using (FileStream file = File.OpenRead(path))
            {
                if (file.Length > 65536)
                    throw new InvalidDataException("RailwaySound.json is too large.");
                settings = (CompanionSettings)parser.ReadObject(file);
            }
            if (settings == null || settings.Profiles == null || settings.Profiles.Count == 0)
                throw new InvalidDataException("RailwaySound.json has no game profiles.");
            Dictionary<string, uint> profiles = new Dictionary<string, uint>(StringComparer.OrdinalIgnoreCase);
            foreach (KeyValuePair<string, uint> profile in settings.Profiles)
            {
                if (profile.Key.Length != 64 || profile.Value == 0 || profile.Value > 0x7fff0000)
                    throw new InvalidDataException("RailwaySound.json has an invalid game profile.");
                foreach (char character in profile.Key)
                    if (!Uri.IsHexDigit(character))
                        throw new InvalidDataException("RailwaySound.json has an invalid game hash.");
                profiles.Add(profile.Key, profile.Value);
            }
            settings.Profiles = profiles;
            settings.Volume = settings.Volume ?? 0.85;
            if (!(settings.Volume >= 0 && settings.Volume <= 1))
                throw new InvalidDataException("RailwaySound.json expects volume between 0 and 1.");
            settings.AssetsDirectory = String.IsNullOrEmpty(settings.AssetsDirectory)
                ? "RailwaySounds" : settings.AssetsDirectory;
            settings.WhistleKey = String.IsNullOrEmpty(settings.WhistleKey)
                ? "0" : settings.WhistleKey.ToUpperInvariant();
            if (settings.WhistleKey.Length != 1 || !IsWhistleKey(settings.WhistleKey[0]))
                throw new InvalidDataException("RailwaySound.json expects one letter or digit for whistle_key.");
            return settings;
        }

        static bool IsWhistleKey(char key)
        {
            return (key >= '0' && key <= '9') || (key >= 'A' && key <= 'Z');
        }
    }

    internal static class RailwaySoundEntry
    {
        static int FindGame(string expectedPath)
        {
            Process[] candidates = Process.GetProcessesByName("game");
            try
            {
                foreach (Process candidate in candidates)
                {
                    try
                    {
                        ProcessModule module = candidate.MainModule;
                        if (module != null && String.Equals(Path.GetFullPath(module.FileName), expectedPath,
                                                            StringComparison.OrdinalIgnoreCase))
                            return candidate.Id;
                    }
                    catch (System.ComponentModel.Win32Exception) { }
                    catch (InvalidOperationException) { }
                }
            }
            finally { foreach (Process candidate in candidates) candidate.Dispose(); }
            return 0;
        }

        static int Play(int pid, string game, string directory)
        {
            CompanionSettings settings = CompanionSettings.Load(Path.Combine(directory, "RailwaySound.json"));
            string assets = Path.GetFullPath(Path.Combine(directory, settings.AssetsDirectory));
            return RailwaySound.Run(pid, game, settings.Profiles, assets, settings.Volume.Value,
                                    settings.WhistleKey[0]) ? 0 : 1;
        }

        static string Hash(Stream data)
        {
            using (SHA256 sha = SHA256.Create())
                return BitConverter.ToString(sha.ComputeHash(data)).Replace("-", String.Empty);
        }

        static int WaitForGame(string game, string directory, TimeSpan timeout)
        {
            string config = Path.Combine(directory, "RailwaySound.json");
            string installed = Path.Combine(directory, "RailwaySound.exe");
            string key;
            using (MemoryStream path = new MemoryStream(Encoding.UTF8.GetBytes(game.ToUpperInvariant())))
                key = Hash(path);
            using (SessionLock watcher = SessionLock.TryEnter(@"Local\QuarryNo17RailwayWatch-" + key))
            {
                if (watcher == null) return 0;
                SoundLog.Write("Watching the selected game installation for Railway Sound.");
                Stopwatch timer = Stopwatch.StartNew();
                DateTime gameStamp = DateTime.MinValue, configStamp = DateTime.MinValue;
                while (timer.Elapsed < timeout)
                {
                    if (!File.Exists(installed) || !File.Exists(config) || !File.Exists(game))
                    {
                        SoundLog.Write("Railway Sound is no longer installed in the selected game directory.");
                        return 0;
                    }
                    DateTime gameNow = File.GetLastWriteTimeUtc(game), configNow = File.GetLastWriteTimeUtc(config);
                    if (gameNow != gameStamp || configNow != configStamp)
                    {
                        string digest;
                        using (FileStream file = File.Open(game, FileMode.Open, FileAccess.Read, FileShare.ReadWrite | FileShare.Delete))
                            digest = Hash(file);
                        CompanionSettings settings = CompanionSettings.Load(config);
                        if (!settings.Profiles.ContainsKey(digest))
                        {
                            SoundLog.Write("The selected game no longer has an installed railway sound profile. SHA-256 " + digest + ".");
                            return 0;
                        }
                        gameStamp = gameNow;
                        configStamp = configNow;
                    }
                    int pid = FindGame(game);
                    if (pid != 0 && Play(pid, game, directory) == 0) return 0;
                    Thread.Sleep(750);
                }
                SoundLog.Write("No matching game was running during the wait. Direct Steam starts still use the in-game audio bridge.");
                return 0;
            }
        }

        public static int Main(string[] args)
        {
            try
            {
                if (!Environment.Is64BitProcess) throw new InvalidOperationException("Railway Sound requires 64-bit Windows.");
                string directory = AppDomain.CurrentDomain.BaseDirectory;
                string game = Path.GetFullPath(Path.Combine(directory, "..", "game.exe"));
                if (args.Length == 2 && args[0] == "--wait")
                {
                    game = Path.GetFullPath(args[1]);
                    return WaitForGame(game, Path.Combine(Path.GetDirectoryName(game), "Railway_Sound"), TimeSpan.FromMinutes(10));
                }
                int pid;
                if (args.Length == 0)
                {
                    pid = FindGame(game);
                    if (pid == 0)
                    {
                        SoundLog.Write("Manual start: open Groundwork first, then run RailwaySound.exe to retry audio.");
                        return 0;
                    }
                }
                else if (args.Length != 1 || !Int32.TryParse(args[0], NumberStyles.None, CultureInfo.InvariantCulture, out pid) || pid <= 0)
                    throw new ArgumentException("Expected a game PID or --wait and the absolute game.exe path.");
                return Play(pid, game, directory);
            }
            catch (Exception error)
            {
                SoundLog.Write("Railway Sound stopped: " + error.GetType().Name + ": " + error.Message);
                return 1;
            }
        }
    }
}
