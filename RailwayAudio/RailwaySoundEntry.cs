using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Globalization;
using System.IO;
using System.Runtime.Serialization;
using System.Runtime.Serialization.Json;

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
        public static int Main(string[] args)
        {
            int processId;
            if (!Environment.Is64BitProcess || args.Length != 1 ||
                !Int32.TryParse(args[0], NumberStyles.None, CultureInfo.InvariantCulture, out processId) || processId <= 0)
                return 1;
            try
            {
                string directory = AppDomain.CurrentDomain.BaseDirectory;
                CompanionSettings settings = CompanionSettings.Load(Path.Combine(directory, "RailwaySound.json"));
                string game = Path.GetFullPath(Path.Combine(directory, "..", "game.exe"));
                string assets = Path.GetFullPath(Path.Combine(directory, settings.AssetsDirectory));
                return RailwaySound.Run(processId, game, settings.Profiles, assets,
                                         settings.Volume.Value, settings.WhistleKey[0]) ? 0 : 1;
            }
            catch (Exception error)
            {
                Trace.WriteLine("Railway Sound could not start: " + error.Message);
                return 1;
            }
        }
    }
}
