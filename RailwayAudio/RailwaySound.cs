using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Globalization;
using System.IO;
using System.Runtime.InteropServices;
using System.Security.Cryptography;
using System.Threading;

namespace QuarryRailway
{
    internal static class SoundLog
    {
        internal static void Write(string message)
        {
            try
            {
                string directory = Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData),
                                                "SetAName", "GroundworkModLauncher");
                Directory.CreateDirectory(directory);
                string path = Path.Combine(directory, "RailwaySound.log");
                using (FileStream stream = new FileStream(path, FileMode.OpenOrCreate, FileAccess.ReadWrite, FileShare.Read))
                {
                    if (stream.Length > 131072) stream.SetLength(0);
                    stream.Seek(0, SeekOrigin.End);
                    using (StreamWriter writer = new StreamWriter(stream))
                        writer.WriteLine(DateTime.Now.ToString("yyyy-MM-dd HH:mm:ss", CultureInfo.InvariantCulture) + "  " + message);
                }
            }
            catch (IOException) { }
            catch (UnauthorizedAccessException) { }
        }
    }

    // Use the Windows kernel namespace directly so the game's native bridge and
    // every managed runtime see the same playback owner.
    internal sealed class SessionLock : IDisposable
    {
        readonly IntPtr handle;
        SessionLock(IntPtr value) { handle = value; }

        internal static SessionLock TryEnter(string name)
        {
            IntPtr marker = Native.CreateMutexW(IntPtr.Zero, false, name);
            if (marker == IntPtr.Zero)
                throw new System.ComponentModel.Win32Exception(Marshal.GetLastWin32Error(), "Cannot create railway sound session lock.");
            uint result = Native.WaitForSingleObject(marker, 0);
            if (result == 0 || result == 0x80) return new SessionLock(marker);
            Native.CloseHandle(marker);
            return null;
        }

        public void Dispose()
        {
            Native.ReleaseMutex(handle);
            Native.CloseHandle(handle);
        }
    }

    internal static class Native
    {
        [DllImport("kernel32.dll", CharSet = CharSet.Unicode, ExactSpelling = true, SetLastError = true)]
        internal static extern IntPtr CreateMutexW(IntPtr security, bool initialOwner, string name);
        [DllImport("kernel32.dll")]
        internal static extern bool ReleaseMutex(IntPtr handle);
        [DllImport("kernel32.dll", SetLastError = true)]
        internal static extern IntPtr OpenProcess(uint access, bool inheritHandle, int processId);
        [DllImport("kernel32.dll", SetLastError = true)]
        internal static extern bool ReadProcessMemory(IntPtr process, IntPtr address, [Out] byte[] buffer,
                                                       UIntPtr size, out UIntPtr read);
        [DllImport("kernel32.dll")]
        internal static extern uint WaitForSingleObject(IntPtr handle, uint milliseconds);
        [DllImport("kernel32.dll")]
        internal static extern bool CloseHandle(IntPtr handle);
        [DllImport("user32.dll")]
        internal static extern IntPtr GetForegroundWindow();
        [DllImport("user32.dll")]
        internal static extern uint GetWindowThreadProcessId(IntPtr window, out uint processId);
        [DllImport("user32.dll")]
        internal static extern short GetAsyncKeyState(int virtualKey);
        [DllImport("winmm.dll")]
        internal static extern uint waveOutOpen(out IntPtr handle, uint deviceId, ref WaveFormat format,
                                               IntPtr callback, IntPtr instance, uint flags);
        [DllImport("winmm.dll")]
        internal static extern uint waveOutPrepareHeader(IntPtr handle, IntPtr header, uint size);
        [DllImport("winmm.dll")]
        internal static extern uint waveOutUnprepareHeader(IntPtr handle, IntPtr header, uint size);
        [DllImport("winmm.dll")]
        internal static extern uint waveOutWrite(IntPtr handle, IntPtr header, uint size);
        [DllImport("winmm.dll")]
        internal static extern uint waveOutGetID(IntPtr handle, out uint device);
        [DllImport("winmm.dll", CharSet = CharSet.Unicode, ExactSpelling = true)]
        internal static extern uint waveOutGetDevCapsW(UIntPtr device, out WaveCaps caps, uint size);
        [DllImport("winmm.dll")]
        internal static extern uint waveOutGetVolume(IntPtr handle, out uint level);
        [DllImport("winmm.dll")]
        internal static extern uint waveOutReset(IntPtr handle);
        [DllImport("winmm.dll")]
        internal static extern uint waveOutClose(IntPtr handle);
    }

    [StructLayout(LayoutKind.Sequential, CharSet = CharSet.Unicode)]
    internal struct WaveCaps
    {
        internal ushort Manufacturer, Product;
        internal uint DriverVersion;
        [MarshalAs(UnmanagedType.ByValTStr, SizeConst = 32)]
        internal string Name;
        internal uint Formats;
        internal ushort Channels, Reserved;
        internal uint Support;
    }

    [StructLayout(LayoutKind.Sequential, Pack = 2)]
    internal struct WaveFormat
    {
        internal ushort Tag, Channels;
        internal uint SamplesPerSecond, AverageBytesPerSecond;
        internal ushort BlockAlign, BitsPerSample, ExtraSize;
    }

    [StructLayout(LayoutKind.Sequential)]
    internal struct WaveHeader
    {
        internal IntPtr Data;
        internal uint BufferLength, BytesRecorded;
        internal IntPtr User;
        internal uint Flags, Loops;
        internal IntPtr Next, Reserved;
    }

    internal sealed class WaveOutput : IDisposable
    {
        const int FrameCount = 512;
        readonly double sourceStep;
        static readonly uint HeaderSize = (uint)Marshal.SizeOf(typeof(WaveHeader));
        static readonly int FlagsOffset = Marshal.OffsetOf(typeof(WaveHeader), "Flags").ToInt32();
        readonly short[] stereo = new short[FrameCount * 2];
        readonly Buffer[] queue = new Buffer[4];
        IntPtr handle;

        sealed class Buffer
        {
            internal IntPtr Header, Samples;
            internal bool Prepared, Written;
        }

        internal WaveOutput()
        {
            WaveFormat format = new WaveFormat();
            format.Tag = 1;
            format.Channels = 2;
            format.SamplesPerSecond = 48000;
            format.BlockAlign = 4;
            format.BitsPerSample = 16;
            format.AverageBytesPerSecond = format.SamplesPerSecond * format.BlockAlign;
            try
            {
                uint status = Native.waveOutOpen(out handle, uint.MaxValue, ref format,
                                                 IntPtr.Zero, IntPtr.Zero, 0);
                if (status == 32) // WAVERR_BADFORMAT: try the other standard stereo rate.
                {
                    format.SamplesPerSecond = 44100;
                    format.AverageBytesPerSecond = format.SamplesPerSecond * format.BlockAlign;
                    status = Native.waveOutOpen(out handle, uint.MaxValue, ref format, IntPtr.Zero, IntPtr.Zero, 0);
                }
                Require(status, "open the playback device");
                sourceStep = 48000.0 / format.SamplesPerSecond;
                uint device, level;
                WaveCaps caps;
                string endpoint = "default Windows device";
                if (Native.waveOutGetID(handle, out device) == 0 &&
                    Native.waveOutGetDevCapsW(new UIntPtr(device), out caps, (uint)Marshal.SizeOf(typeof(WaveCaps))) == 0)
                    endpoint = caps.Name;
                string volume = Native.waveOutGetVolume(handle, out level) == 0 && level == 0 ?
                    " (Windows reports zero output volume)" : String.Empty;
                SoundLog.Write("Opened " + endpoint + " at " + format.SamplesPerSecond + " Hz stereo" + volume + ".");
                for (int i = 0; i < queue.Length; ++i)
                {
                    Buffer buffer = new Buffer();
                    queue[i] = buffer;
                    buffer.Samples = Marshal.AllocHGlobal(FrameCount * 4);
                    buffer.Header = Marshal.AllocHGlobal((int)HeaderSize);
                    WaveHeader header = new WaveHeader();
                    header.Data = buffer.Samples;
                    header.BufferLength = FrameCount * 4;
                    Marshal.StructureToPtr(header, buffer.Header, false);
                    Require(Native.waveOutPrepareHeader(handle, buffer.Header, HeaderSize),
                            "prepare a playback buffer");
                    buffer.Prepared = true;
                }
            }
            catch
            {
                Dispose();
                throw;
            }
        }

        // Requeue ready buffers in queue order, including after app delays
        // that leave more than one buffer complete at once.
        int next;
        internal bool SentAudio { get; private set; }

        internal void Pump(SteamMixer mixer)
        {
            for (int i = 0; i < queue.Length; ++i)
            {
                Buffer buffer = queue[next];
                if (buffer.Written && (Marshal.ReadInt32(buffer.Header, FlagsOffset) & 1) == 0)
                    return;
                mixer.Mix(stereo, sourceStep);
                Marshal.Copy(stereo, 0, buffer.Samples, stereo.Length);
                Require(Native.waveOutWrite(handle, buffer.Header, HeaderSize), "queue train audio");
                if (!SentAudio && Array.Exists(stereo, sample => sample != 0))
                {
                    SentAudio = true;
                    SoundLog.Write("First non-silent stereo buffer accepted by the Windows playback device.");
                }
                buffer.Written = true;
                next = (next + 1) % queue.Length;
            }
        }

        static void Require(uint status, string action)
        {
            if (status != 0)
                throw new InvalidOperationException("Couldn't " + action + " (Windows audio error " +
                                                    status.ToString(CultureInfo.InvariantCulture) + ").");
        }

        public void Dispose()
        {
            if (handle == IntPtr.Zero)
                return;
            Native.waveOutReset(handle);
            foreach (Buffer buffer in queue)
            {
                if (buffer == null)
                    continue;
                // Retain any memory Windows still owns if the device failed.
                if (buffer.Prepared && Native.waveOutUnprepareHeader(handle, buffer.Header, HeaderSize) != 0)
                    continue;
                if (buffer.Header != IntPtr.Zero)
                    Marshal.FreeHGlobal(buffer.Header);
                if (buffer.Samples != IntPtr.Zero)
                    Marshal.FreeHGlobal(buffer.Samples);
            }
            Native.waveOutClose(handle);
            handle = IntPtr.Zero;
        }
    }

    internal struct Snapshot
    {
        internal const uint Magic = 0x31534e54, LastPhase = 320000000;
        internal const int PacketSize = 72;
        internal uint Flags, Phase, ChuffSerial, DriverSeatEvents;
        internal bool HasChuffSync;
        internal float Speed, EngineX, EngineY, EngineZ, ListenerX, ListenerY, ListenerZ, RightX, RightZ;
        internal ulong Timestamp;

        internal bool Audible(long ageMilliseconds)
        {
            return (Flags & 1) != 0 && ageMilliseconds <= 1000;
        }

        internal static bool TryDecode(byte[] data, uint sequence, out Snapshot output)
        {
            output = new Snapshot();
            if (data.Length < 64 || (sequence & 1) != 0 || BitConverter.ToUInt32(data, 0) != sequence ||
                BitConverter.ToUInt32(data, 4) != Magic)
                return false;
            uint version = BitConverter.ToUInt32(data, 8);
            if (version != 1 && (version != 2 || data.Length < PacketSize))
                return false;
            output.Flags = BitConverter.ToUInt32(data, 12);
            output.HasChuffSync = version == 2 && (output.Flags & 32) != 0;
            if (output.HasChuffSync)
                output.ChuffSerial = BitConverter.ToUInt32(data, 64);
            if (version == 2)
                output.DriverSeatEvents = BitConverter.ToUInt32(data, 68);
            output.Timestamp = BitConverter.ToUInt64(data, 16);
            output.Phase = BitConverter.ToUInt32(data, 24);
            output.Speed = BitConverter.ToSingle(data, 28);
            output.EngineX = BitConverter.ToSingle(data, 32);
            output.EngineY = BitConverter.ToSingle(data, 36);
            output.EngineZ = BitConverter.ToSingle(data, 40);
            output.ListenerX = BitConverter.ToSingle(data, 44);
            output.ListenerY = BitConverter.ToSingle(data, 48);
            output.ListenerZ = BitConverter.ToSingle(data, 52);
            output.RightX = BitConverter.ToSingle(data, 56);
            output.RightZ = BitConverter.ToSingle(data, 60);
            return ((output.Flags & 16) != 0 || output.Phase <= LastPhase) &&
                   Math.Abs(output.Speed) <= 20 && output.Timestamp != 0 &&
                   Math.Abs(output.EngineX) < 1000000 && Math.Abs(output.EngineY) < 1000000 &&
                   Math.Abs(output.EngineZ) < 1000000 && Math.Abs(output.ListenerX) < 1000000 &&
                   Math.Abs(output.ListenerY) < 1000000 && Math.Abs(output.ListenerZ) < 1000000 &&
                   Math.Abs(output.RightX) <= 1.01 && Math.Abs(output.RightZ) <= 1.01;
        }
    }

    internal sealed class DriverSeatLog
    {
        int lastSequence;

        internal void Observe(uint recent)
        {
            int sequence = (int)(recent >> 16);
            if (sequence == 0 || sequence == lastSequence)
                return;

            int elapsed = sequence >= lastSequence ? sequence - lastSequence :
                          UInt16.MaxValue - lastSequence + sequence;
            if (lastSequence != 0 && elapsed > 2)
                SoundLog.Write("Missed driver seat events between telemetry samples (" +
                               (elapsed - 2).ToString(CultureInfo.InvariantCulture) + ").");
            if (elapsed >= 2 || lastSequence == 0)
                Log(sequence == 1 ? UInt16.MaxValue : sequence - 1, (byte)(recent >> 8));
            Log(sequence, (byte)recent);
            lastSequence = sequence;
        }

        static void Log(int sequence, byte reason)
        {
            string description;
            switch (reason)
            {
                case 1: description = "boarded locomotive"; break;
                case 2: description = "stepped down after pressing E"; break;
                case 3: description = "game reported stock vehicle mode"; break;
                case 4: description = "game world changed"; break;
                case 5: description = "walking state became unavailable"; break;
                default: return;
            }
            SoundLog.Write("Driver seat " + sequence.ToString(CultureInfo.InvariantCulture) + " " + description + ".");
        }
    }

    internal sealed class GameLink : IDisposable
    {
        const uint ReadAndWaitAccess = 0x10 | 0x1000 | 0x100000;
        readonly byte[] packet = new byte[Snapshot.PacketSize];
        readonly byte[] currentSequence = new byte[4];
        readonly int processId;
        readonly IntPtr baseAddress;
        IntPtr process;

        GameLink(int id, IntPtr handle, IntPtr address)
        {
            processId = id;
            process = handle;
            baseAddress = address;
        }

        internal static GameLink Attach(int id, string expectedPath, IDictionary<string, uint> profiles)
        {
            IntPtr handle = Native.OpenProcess(ReadAndWaitAccess, false, id);
            if (handle == IntPtr.Zero)
            {
                SoundLog.Write("Cannot open game PID " + id + " for audio telemetry. Windows error " + Marshal.GetLastWin32Error() + ".");
                return null;
            }
            try
            {
                using (Process candidate = Process.GetProcessById(id))
                {
                    ProcessModule module = candidate.MainModule;
                    if (module == null || !String.Equals(Path.GetFullPath(module.FileName), expectedPath,
                                                         StringComparison.OrdinalIgnoreCase))
                    {
                        SoundLog.Write("PID " + id + " is outside the selected game installation.");
                        return null;
                    }
                    string digest;
                    using (SHA256 sha = SHA256.Create())
                    using (FileStream data = File.Open(expectedPath, FileMode.Open, FileAccess.Read, FileShare.ReadWrite | FileShare.Delete))
                        digest = BitConverter.ToString(sha.ComputeHash(data)).Replace("-", String.Empty);
                    uint packetRva;
                    if (!profiles.TryGetValue(digest, out packetRva) || packetRva == 0)
                    {
                        SoundLog.Write("Installed executable has no audio profile. SHA-256 " + digest + ".");
                        return null;
                    }
                    if ((long)packetRva + Snapshot.PacketSize > module.ModuleMemorySize ||
                        Native.WaitForSingleObject(handle, 0) != 0x102)
                    {
                        SoundLog.Write("Game exited or its telemetry address is outside the loaded image (PID " + id + ").");
                        return null;
                    }
                    SoundLog.Write("Attached to game PID " + id + ", build " + digest.Substring(0,12) +
                                   ", telemetry RVA 0x" + packetRva.ToString("x", CultureInfo.InvariantCulture) + ".");
                    GameLink game = new GameLink(id, handle, IntPtr.Add(module.BaseAddress, (int)packetRva));
                    handle = IntPtr.Zero;
                    return game;
                }
            }
            finally
            {
                if (handle != IntPtr.Zero)
                    Native.CloseHandle(handle);
            }
        }

        internal bool Running
        {
            get { return Native.WaitForSingleObject(process, 0) == 0x102; }
        }

        internal bool Foreground
        {
            get
            {
                uint owner;
                IntPtr window = Native.GetForegroundWindow();
                return window != IntPtr.Zero && Native.GetWindowThreadProcessId(window, out owner) != 0 &&
                       owner == (uint)processId;
            }
        }

        bool Read(byte[] data)
        {
            UIntPtr size = new UIntPtr((uint)data.Length);
            UIntPtr read;
            return Native.ReadProcessMemory(process, baseAddress, data, size, out read) && read == size;
        }

        internal bool Sample(out Snapshot snapshot)
        {
            snapshot = new Snapshot();
            for (int retry = 0; retry < 3; ++retry)
                if (Read(packet) && Read(currentSequence) &&
                    Snapshot.TryDecode(packet, BitConverter.ToUInt32(currentSequence, 0), out snapshot))
                    return true;
            return false;
        }

        public void Dispose()
        {
            if (process != IntPtr.Zero)
                Native.CloseHandle(process);
            process = IntPtr.Zero;
        }
    }

    internal static class Clip
    {
        internal static float[] ReadOptional(string assets, string name)
        {
            return File.Exists(Path.Combine(assets, name + ".wav")) ? Read(assets, name) : null;
        }

        internal static float[] Read(string assets, string name)
        {
            string path = Path.Combine(assets, name + ".wav");
            using (BinaryReader source = new BinaryReader(File.OpenRead(path)))
            {
                if (source.ReadUInt32() != 0x46464952)
                    throw new InvalidDataException(name + " must be a PCM WAV file.");
                source.ReadUInt32();
                if (source.ReadUInt32() != 0x45564157)
                    throw new InvalidDataException(name + " must be a PCM WAV file.");
                bool validFormat = false;
                while (source.BaseStream.Length - source.BaseStream.Position >= 8)
                {
                    uint type = source.ReadUInt32(), size = source.ReadUInt32();
                    long next = source.BaseStream.Position + size + (size & 1);
                    if (next > source.BaseStream.Length)
                        break;
                    if (type == 0x20746d66 && size >= 16)
                    {
                        ushort format = source.ReadUInt16(), channels = source.ReadUInt16();
                        uint rate = source.ReadUInt32();
                        source.ReadUInt32();
                        ushort block = source.ReadUInt16(), bits = source.ReadUInt16();
                        validFormat = format == 1 && channels == 1 && rate == 48000 && bits == 16 && block == 2;
                    }
                    else if (type == 0x61746164 && validFormat && size >= 4 && size <= 5760000 && (size & 1) == 0)
                    {
                        float[] samples = new float[size / 2];
                        for (int i = 0; i < samples.Length; ++i)
                            samples[i] = source.ReadInt16() / 32768f;
                        return samples;
                    }
                    source.BaseStream.Position = next;
                }
                throw new InvalidDataException(name + " must contain 48 kHz mono 16-bit PCM.");
            }
        }
    }

    internal sealed class SteamMixer
    {
        const float ChuffSpacing = (float)(Math.PI * 1.46 / 4.0);
        const float PhaseToDistance = 3.0f / 10000000.0f;
        const double Smooth = .0025;
        const double SteamFullDistance = 4.0;
        const double SteamSilentDistance = 14.0;
        static readonly double[] JointSpacings = { 11.5, 15.2, 17.3, 13.7, 18.8 };
        static readonly double[] StrokeGains = { 1.0, .90, 1.04, .94 };
        static readonly double[] StrokeRates = { 1.015, .970, 1.028, .989 };
        readonly float[] idle, rolling, drift, clack, whistle, brake;
        readonly float[][] strokes = new float[4][];
        readonly Voice[] voices = new Voice[16];
        readonly double master;
        double idleIndex, rollingIndex, chuffDistance, jointDistance, axleDistance;
        double left, right, wantedLeft, wantedRight, speed, wantedSpeed;
        double air, wantedAir, filtered, acceleration, previousSpeed, wantedPull;
        double steamReach, wantedSteamReach;
        uint lastPhase, lastChuffSerial;
        ulong previousTimestamp;
        bool havePhase, lastWhistle, lastBrake, lastLoop, lastChuffSync;
        int voiceIndex, beat, joint;

        struct Voice
        {
            internal float[] Clip;
            internal double Index, Rate, Level;
            internal bool NearbySteam;
        }

        internal SteamMixer(string path, double volume)
        {
            idle = Clip.Read(path, "steam_idle");
            rolling = Clip.Read(path, "rolling_loop");
            strokes[0] = Clip.Read(path, "exhaust_chuff");
            strokes[1] = Clip.ReadOptional(path, "exhaust_chuff_2") ?? strokes[0];
            strokes[2] = Clip.ReadOptional(path, "exhaust_chuff_3") ?? strokes[0];
            strokes[3] = Clip.ReadOptional(path, "exhaust_chuff_4") ?? strokes[0];
            drift = Clip.ReadOptional(path, "exhaust_drift");
            clack = Clip.Read(path, "rail_clack");
            whistle = Clip.Read(path, "whistle");
            brake = Clip.Read(path, "brake");
            master = volume;
        }

        internal void SetState(Snapshot state, bool active, bool whistleDown)
        {
            if (!active)
            {
                wantedLeft = wantedRight = wantedSpeed = 0;
                wantedSteamReach = 0;
                havePhase = false;
                lastWhistle = true;
                lastBrake = false;
                previousTimestamp = 0;
                acceleration = 0;
                return;
            }

            double dx = state.EngineX - state.ListenerX;
            double dy = state.EngineY - state.ListenerY;
            double dz = state.EngineZ - state.ListenerZ;
            bool riding = (state.Flags & 2) != 0;
            double distance = riding ? 4.0 : Math.Sqrt(dx * dx + dy * dy + dz * dz);
            double far = Math.Max(0, 1 - Math.Max(0, distance - 62) / 53);
            double attenuation = far / (1 + Math.Pow(distance / 18, 1.55));
            double horizontal = Math.Sqrt(dx * dx + dz * dz);
            double stereo = !riding && horizontal > .001 ? (dx * state.RightX + dz * state.RightZ) / horizontal : 0;
            stereo *= Math.Min(1, distance / 5) * .80;
            stereo = Math.Max(-.85, Math.Min(.85, stereo));
            double balance = (stereo + 1) * Math.PI / 4;
            wantedLeft = Math.Cos(balance) * attenuation * master;
            wantedRight = Math.Sin(balance) * attenuation * master;
            wantedAir = riding ? .30 : .66 / (1 + distance / 34);
            double steamFade = Math.Max(0, Math.Min(1,
                (SteamSilentDistance - distance) / (SteamSilentDistance - SteamFullDistance)));
            wantedSteamReach = steamFade * steamFade * (3 - 2 * steamFade);
            wantedSpeed = Math.Abs(state.Speed);
            bool braking = (state.Flags & 8) != 0;
            UpdateExhaustPressure(state.Timestamp, braking);

            bool loop = (state.Flags & 16) != 0;
            if (havePhase && lastLoop == loop)
            {
                // A loop frame carries cumulative wheel travel in micrometres,
                // so unsigned subtraction also handles an odometer rollover.
                double distanceStep = loop ? unchecked(state.Phase - lastPhase) / 1000000.0
                    : Math.Abs((double)state.Phase - lastPhase) * PhaseToDistance;
                if (distanceStep <= 3.5)
                {
                    if (state.HasChuffSync)
                    {
                        uint events = unchecked(state.ChuffSerial - lastChuffSerial);
                        if (lastChuffSync && events > 0 && events <= 16 && wantedSpeed >= .055)
                            PlayChuff();
                        chuffDistance = 0;
                    }
                    else
                    {
                        chuffDistance += distanceStep;
                        if (chuffDistance >= ChuffSpacing && wantedSpeed >= .055)
                        {
                            chuffDistance %= ChuffSpacing;
                            PlayChuff();
                        }
                    }
                    PlayJoint(distanceStep);
                }
                else
                {
                    chuffDistance = jointDistance = axleDistance = 0;
                }
            }
            else
            {
                chuffDistance = .75 * ChuffSpacing;
                jointDistance = .34 * JointSpacings[joint];
                axleDistance = 0;
            }
            lastPhase = state.Phase;
            lastLoop = loop;
            lastChuffSerial = state.ChuffSerial;
            lastChuffSync = state.HasChuffSync;
            havePhase = true;
            if (braking && !lastBrake && wantedSpeed > .6)
                Play(brake, .35, 1);
            lastBrake = braking;

            if (whistleDown && !lastWhistle)
                Play(whistle, .68, 1);
            lastWhistle = whistleDown;
        }

        void UpdateExhaustPressure(ulong timestamp, bool braking)
        {
            if (timestamp != previousTimestamp)
            {
                double elapsed = previousTimestamp != 0 && timestamp > previousTimestamp
                    ? (timestamp - previousTimestamp) / 10000000.0 : 0;
                if (elapsed >= .003 && elapsed <= .25)
                {
                    double change = (wantedSpeed - previousSpeed) / elapsed;
                    double measured = Math.Max(-3.0, Math.Min(3.0, change));
                    acceleration += (measured - acceleration) * Math.Min(1, elapsed * 6);
                }
                else if (elapsed > .25 || elapsed == 0)
                    acceleration = 0;
                previousSpeed = wantedSpeed;
                previousTimestamp = timestamp;
            }
            wantedPull = braking ? .07 : Math.Max(.13, Math.Min(1, .28 + acceleration * .46));
        }

        void PlayJoint(double distance)
        {
            if (wantedSpeed < .08)
                return;
            if (axleDistance > 0)
            {
                axleDistance -= distance;
                if (axleDistance <= 0)
                    Play(clack, .13 + Math.Min(7, wantedSpeed) * .016, .88);
            }
            jointDistance += distance;
            double span = JointSpacings[joint];
            if (jointDistance < span)
                return;
            jointDistance -= span;
            joint = (joint + 1) % JointSpacings.Length;
            Play(clack, .19 + Math.Min(7, wantedSpeed) * .020, 1.02);
            axleDistance = .97;
        }

        void PlayChuff()
        {
            int stroke = beat++ & 3;
            double wheelRate = .965 + Math.Min(wantedSpeed, 10) * .013;
            double level = (.26 + wantedPull * .59) * StrokeGains[stroke];
            Play(strokes[stroke], level, wheelRate * StrokeRates[stroke]);
            if (drift != null)
                Play(drift, .22 * (1 - wantedPull), wheelRate * StrokeRates[stroke], true);
        }

        void Play(float[] clip, double level, double rate, bool nearbySteam = false)
        {
            voices[voiceIndex++] = new Voice { Clip = clip, Index = 0, Level = level, Rate = rate, NearbySteam = nearbySteam };
            if (voiceIndex == voices.Length)
                voiceIndex = 0;
        }

        static float Loop(float[] clip, ref double index, double rate)
        {
            int offset = (int)index;
            int following = offset + 1 < clip.Length ? offset + 1 : 0;
            float sample = (float)(clip[offset] + (clip[following] - clip[offset]) * (index - offset));
            index += rate;
            if (index >= clip.Length)
                index -= clip.Length;
            return sample;
        }

        static short Limit(double sample)
        {
            return (short)(Math.Max(-.96, Math.Min(.96, sample)) * 32767);
        }

        internal void Mix(short[] stereo, double sourceStep = 1.0)
        {
            for (int frame = 0; frame < stereo.Length; frame += 2)
            {
                left += (wantedLeft - left) * Smooth;
                right += (wantedRight - right) * Smooth;
                speed += (wantedSpeed - speed) * Smooth;
                air += (wantedAir - air) * Smooth;
                steamReach += (wantedSteamReach - steamReach) * Smooth;
                double moving = Math.Min(1, speed / 5.3);
                double sample = Loop(idle, ref idleIndex, sourceStep) * (.34 - .13 * moving) * steamReach +
                    Loop(rolling, ref rollingIndex, (.66 + moving * .46) * sourceStep) * Math.Sqrt(moving) * .53;
                for (int i = 0; i < voices.Length; ++i)
                {
                    Voice voice = voices[i];
                    if (voice.Clip == null)
                        continue;
                    int offset = (int)voice.Index;
                    if (offset + 1 >= voice.Clip.Length)
                    {
                        voices[i].Clip = null;
                        continue;
                    }
                    double level = voice.NearbySteam ? voice.Level * steamReach : voice.Level;
                    sample += (voice.Clip[offset] + (voice.Clip[offset + 1] - voice.Clip[offset]) *
                               (voice.Index - offset)) * level;
                    voices[i].Index += voice.Rate * sourceStep;
                }
                filtered += (sample - filtered) * (air * sourceStep);
                stereo[frame] = Limit(filtered * left);
                stereo[frame + 1] = Limit(filtered * right);
            }
        }
    }

    public static class RailwaySound
    {
        internal static bool Run(int processId, string gamePath, IDictionary<string, uint> profiles,
                                 string assets, double volume, int whistleVirtualKey)
        {
            string name = @"Local\QuarryNo17RailwaySound-" + processId.ToString(CultureInfo.InvariantCulture);
            using (SessionLock owner = SessionLock.TryEnter(name))
            {
                if (owner == null) return true;
                using (GameLink game = GameLink.Attach(processId, gamePath, profiles))
                {
                    if (game == null) return false;
                    RunAttached(game, assets, volume, whistleVirtualKey);
                    return true;
                }
            }
        }

        static void RunAttached(GameLink game, string assets, double volume, int whistleVirtualKey)
        {
            SteamMixer mixer = new SteamMixer(assets, volume);
            SoundLog.Write("Loaded the six train sound clips. Volume " + volume.ToString("0.00", CultureInfo.InvariantCulture) +
                           (volume == 0 ? " (muted in RailwaySound.json)." : "."));
            Stopwatch clock = Stopwatch.StartNew();
            long refreshed = -2000, nextOpen = 0;
            ulong lastTimestamp = 0;
            bool received = false, reportedWait = false, reportedActive = false, reportedDistance = false;
            Snapshot current = new Snapshot();
            DriverSeatLog driverSeat = new DriverSeatLog();
            WaveOutput output = null;
            string lastError = null;
            try
            {
                while (game.Running)
                {
                    long now = clock.ElapsedMilliseconds;
                    Snapshot read;
                    if (game.Sample(out read))
                    {
                        current = read;
                        driverSeat.Observe(read.DriverSeatEvents);
                        if (read.Timestamp != lastTimestamp)
                        {
                            lastTimestamp = read.Timestamp;
                            refreshed = now;
                            if (!received)
                            {
                                received = true;
                                SoundLog.Write("Received the first valid game telemetry frame.");
                            }
                        }
                    }
                    bool active = current.Audible(now - refreshed);
                    if (!reportedWait && now >= 15000 && !active)
                    {
                        reportedWait = true;
                        SoundLog.Write(received ? "Waiting for an active railway listener." :
                                       "No valid train telemetry yet. Waiting for railway gameplay.");
                    }
                    if (active && !reportedActive)
                    {
                        SoundLog.Write("Railway listener active in the " +
                            ((current.Flags & 64) != 0 ? "walking/cab simulation" : "render camera") + ".");
                        reportedActive = true;
                    }
                    if (active && !reportedDistance && (current.Flags & 2) == 0)
                    {
                        double dx = current.EngineX - current.ListenerX, dy = current.EngineY - current.ListenerY, dz = current.EngineZ - current.ListenerZ;
                        SoundLog.Write("First exterior listener is " + Math.Sqrt(dx*dx + dy*dy + dz*dz).ToString("0.0", CultureInfo.InvariantCulture) + " m from the engine.");
                        reportedDistance = true;
                    }
                    bool whistle = active && (current.Flags & 2) != 0 && game.Foreground &&
                                   Native.GetAsyncKeyState(whistleVirtualKey) < 0;
                    mixer.SetState(current, active, whistle);
                    if (output != null || (active && now >= nextOpen))
                    {
                        try
                        {
                            if (output == null) output = new WaveOutput();
                            output.Pump(mixer);
                            lastError = null;
                        }
                        catch (InvalidOperationException error)
                        {
                            if (lastError != error.Message) SoundLog.Write(error.Message + " Retrying the audio device.");
                            lastError = error.Message;
                            if (output != null) output.Dispose();
                            output = null;
                            nextOpen = now + 2000;
                        }
                    }
                    Thread.Sleep(output == null ? 25 : 4);
                }
            }
            finally
            {
                if (output != null) output.Dispose();
                SoundLog.Write("Game closed. Railway Sound stopped.");
            }
        }
    }
}
